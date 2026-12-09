package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"mime"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "aidm_session"
	sessionTTL    = 12 * time.Hour
	avatarMaxSize = 384
	avatarMaxBody = 512 << 10
)

type accountAPI struct {
	db           *pgxpool.Pool
	cache        *redis.Client
	secureCookie bool
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type accountProfile struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	Nickname  string  `json:"nickname"`
	AvatarURL *string `json:"avatar_url"`
}

func (a *accountAPI) register(w http.ResponseWriter, r *http.Request) {
	input, ok := readCredentials(w, r)
	if !ok {
		return
	}
	nickname := strings.TrimSpace(input.Nickname)
	if length := utf8.RuneCountInString(nickname); length < 2 || length > 40 {
		writeError(w, http.StatusBadRequest, "Имя должно содержать от 2 до 40 символов.")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не удалось создать аккаунт.")
		return
	}
	_, err = a.db.Exec(r.Context(), `
		INSERT INTO users (id, email, password_hash, nickname)
		VALUES ($1::uuid, $2, $3, $4)
	`, uuid.NewString(), input.Email, string(hash), nickname)
	var pgError *pgconn.PgError
	switch {
	case errors.As(err, &pgError) && pgError.Code == "23505" && pgError.ConstraintName == "users_email_key":
		writeError(w, http.StatusConflict, "Аккаунт с этим адресом уже существует.")
	case err != nil:
		writeError(w, http.StatusServiceUnavailable, "Не удалось создать аккаунт.")
	default:
		w.WriteHeader(http.StatusCreated)
	}
}

func (a *accountAPI) login(w http.ResponseWriter, r *http.Request) {
	input, ok := readCredentials(w, r)
	if !ok {
		return
	}
	var userID, hash string
	err := a.db.QueryRow(r.Context(), `
		SELECT id::text, password_hash FROM users WHERE email = $1
	`, input.Email).Scan(&userID, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusServiceUnavailable, "Не удалось выполнить вход.")
		return
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "Неверная почта или пароль.")
		return
	}

	token := rand.Text()
	if err := a.cache.Set(r.Context(), sessionKey(token), userID, sessionTTL).Err(); err != nil {
		writeError(w, http.StatusServiceUnavailable, "Не удалось создать сессию.")
		return
	}
	if old, err := r.Cookie(sessionCookie); err == nil {
		if err := a.cache.Del(r.Context(), sessionKey(old.Value)).Err(); err != nil {
			_ = a.cache.Del(r.Context(), sessionKey(token)).Err()
			writeError(w, http.StatusServiceUnavailable, "Не удалось заменить сессию.")
			return
		}
	}
	a.setCookie(w, token, int(sessionTTL.Seconds()))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (a *accountAPI) requireUser(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Требуется вход.")
		return uuid.Nil, false
	}
	userID, err := a.cache.Get(r.Context(), sessionKey(cookie.Value)).Result()
	if errors.Is(err, redis.Nil) {
		a.setCookie(w, "", -1)
		writeError(w, http.StatusUnauthorized, "Сессия истекла.")
		return uuid.Nil, false
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Не удалось проверить сессию.")
		return uuid.Nil, false
	}
	id, err := uuid.Parse(userID)
	if err != nil {
		a.setCookie(w, "", -1)
		writeError(w, http.StatusUnauthorized, "Сессия недействительна.")
		return uuid.Nil, false
	}
	return id, true
}

func (a *accountAPI) profile(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.requireUser(w, r)
	if !ok {
		return
	}
	var profile accountProfile
	err := a.db.QueryRow(r.Context(), `
		SELECT id::text, email, nickname, avatar_url FROM users WHERE id = $1::uuid
	`, userID).Scan(&profile.ID, &profile.Email, &profile.Nickname, &profile.AvatarURL)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		a.setCookie(w, "", -1)
		writeError(w, http.StatusUnauthorized, "Требуется вход.")
	case err != nil:
		writeError(w, http.StatusServiceUnavailable, "Не удалось загрузить профиль.")
	default:
		writeJSON(w, http.StatusOK, profile)
	}
}

func (a *accountAPI) updateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.requireUser(w, r)
	if !ok {
		return
	}
	var input struct {
		Nickname  string  `json:"nickname"`
		AvatarURL *string `json:"avatar_url"`
	}
	var uploadedAvatar *string
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType == "multipart/form-data" {
		nickname, avatar, ok := readAvatarForm(w, r)
		if !ok {
			return
		}
		input.Nickname, uploadedAvatar = nickname, &avatar
	} else if !readJSON(w, r, &input) {
		return
	}
	nickname := strings.TrimSpace(input.Nickname)
	if n := utf8.RuneCountInString(nickname); n < 2 || n > 40 || strings.ContainsRune(nickname, 0) {
		writeError(w, http.StatusBadRequest, "Имя должно содержать от 2 до 40 символов.")
		return
	}
	avatar := uploadedAvatar
	if input.AvatarURL != nil {
		value := strings.TrimSpace(*input.AvatarURL)
		if value != "" {
			parsed, err := url.Parse(value)
			if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || len(value) > 2048 {
				writeError(w, http.StatusBadRequest, "Укажите HTTPS-адрес изображения.")
				return
			}
			avatar = &value
		}
	}
	var profile accountProfile
	err := a.db.QueryRow(r.Context(), `
		UPDATE users SET nickname = $2, avatar_url = CASE WHEN $4 THEN $3::text ELSE avatar_url END WHERE id = $1
		RETURNING id::text, email, nickname, avatar_url
	`, userID, nickname, avatar, uploadedAvatar != nil || input.AvatarURL != nil).Scan(&profile.ID, &profile.Email, &profile.Nickname, &profile.AvatarURL)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		a.setCookie(w, "", -1)
		writeError(w, http.StatusUnauthorized, "Требуется вход.")
	case err != nil:
		writeError(w, http.StatusServiceUnavailable, "Не удалось сохранить профиль.")
	default:
		writeJSON(w, http.StatusOK, profile)
	}
}

func readAvatarForm(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, avatarMaxBody)
	if err := r.ParseMultipartForm(avatarMaxBody); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			writeError(w, http.StatusRequestEntityTooLarge, "Подготовленная аватарка слишком большая.")
		} else {
			writeError(w, http.StatusBadRequest, "Не удалось прочитать форму профиля.")
		}
		return "", "", false
	}
	defer r.MultipartForm.RemoveAll()
	file, _, err := r.FormFile("avatar")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Выберите файл аватарки.")
		return "", "", false
	}
	defer file.Close()
	config, err := jpeg.DecodeConfig(file)
	if err != nil || config.Width > avatarMaxSize || config.Height > avatarMaxSize {
		writeError(w, http.StatusBadRequest, "Не удалось прочитать изображение аватарки.")
		return "", "", false
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		writeError(w, http.StatusBadRequest, "Не удалось прочитать изображение аватарки.")
		return "", "", false
	}
	image, err := jpeg.Decode(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Не удалось прочитать изображение аватарки.")
		return "", "", false
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, image, &jpeg.Options{Quality: 90}); err != nil {
		writeError(w, http.StatusInternalServerError, "Не удалось сохранить изображение аватарки.")
		return "", "", false
	}
	return r.FormValue("nickname"), "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes()), true
}

func (a *accountAPI) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := a.cache.Del(r.Context(), sessionKey(cookie.Value)).Err(); err != nil {
			writeError(w, http.StatusServiceUnavailable, "Не удалось завершить сессию.")
			return
		}
	}
	a.setCookie(w, "", -1)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (a *accountAPI) setCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		Secure: a.secureCookie, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func sessionKey(token string) string {
	hash := sha256.Sum256([]byte(token))
	return "aidm:auth:" + hex.EncodeToString(hash[:])
}

func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var input credentials
	if !readJSON(w, r, &input) {
		return input, false
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	address, err := mail.ParseAddress(input.Email)
	if err != nil || address.Address != input.Email || len(input.Email) > 254 {
		writeError(w, http.StatusBadRequest, "Проверьте адрес электронной почты.")
		return input, false
	}
	if utf8.RuneCountInString(input.Password) < 8 || len(input.Password) > 72 {
		writeError(w, http.StatusBadRequest, "Пароль должен содержать от 8 символов и занимать до 72 байт.")
		return input, false
	}
	return input, true
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Ожидается JSON.")
		return false
	}
	body := http.MaxBytesReader(w, r.Body, 65536)
	defer body.Close()
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeError(w, http.StatusBadRequest, "Некорректные данные формы.")
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	if stream, ok := w.(*turnStream); ok {
		stream.finish(status, value)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
