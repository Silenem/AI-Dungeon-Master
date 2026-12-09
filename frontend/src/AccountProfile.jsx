import { useEffect, useState } from 'react';
import { Link, useOutletContext } from 'react-router-dom';
import { api, loginPath } from './api.js';
import { CharacterList } from './MyCharacters.jsx';

const avatarTypes = ['image/jpeg', 'image/png', 'image/webp'];
const avatarSize = 384;
const avatarInputLimit = 8 * 1024 * 1024;

async function prepareAvatar(file) {
  const image = await createImageBitmap(file);
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = avatarSize;
  const context = canvas.getContext('2d');
  try {
    const side = Math.min(image.width, image.height);
    context.fillStyle = '#40545b';
    context.fillRect(0, 0, avatarSize, avatarSize);
    context.drawImage(image, (image.width - side) / 2, (image.height - side) / 2, side, side, 0, 0, avatarSize, avatarSize);
  } finally {
    image.close();
  }
  const blob = await new Promise(resolve => canvas.toBlob(resolve, 'image/jpeg', 0.94));
  if (!blob) throw new Error('Не удалось подготовить изображение.');
  return { blob, name: file.name, preview: URL.createObjectURL(blob) };
}

export default function AccountProfile() {
  const { profile, setProfile } = useOutletContext();
  const [nickname, setNickname] = useState(profile.nickname);
  const [avatar, setAvatar] = useState(null);
  const [avatarFailed, setAvatarFailed] = useState('');
  const [operation, setOperation] = useState('');
  const [status, setStatus] = useState({ text: '', error: false });
  const picture = avatar?.preview || profile.avatar_url;

  useEffect(() => {
    return () => {
      if (avatar) URL.revokeObjectURL(avatar.preview);
    };
  }, [avatar]);

  async function selectAvatar(event) {
    const file = event.target.files[0];
    event.target.value = '';
    if (!file) return;
    if (!avatarTypes.includes(file.type) || file.size > avatarInputLimit) {
      setStatus({ text: 'Выбери изображение JPG, PNG или WebP размером до 8 МБ.', error: true });
      return;
    }
    setOperation('prepare');
    setStatus({ text: '', error: false });
    try {
      setAvatar(await prepareAvatar(file));
    } catch {
      setStatus({ text: 'Не удалось открыть изображение. Попробуй другой файл.', error: true });
    } finally {
      setOperation('');
    }
  }

  async function save(event) {
    event.preventDefault();
    setOperation('save');
    setStatus({ text: '', error: false });
    try {
      let body = { nickname };
      if (avatar) {
        body = new FormData();
        body.set('nickname', nickname);
        body.set('avatar', avatar.blob, 'avatar.jpg');
      }
      const updated = await api('/me', { method: 'PATCH', body });
      setProfile(updated);
      setNickname(updated.nickname);
      setAvatar(null);
      setAvatarFailed('');
      setStatus({ text: 'Профиль сохранён.', error: false });
    } catch (error) {
      setStatus({ text: error.message, error: true });
    } finally {
      setOperation('');
    }
  }

  async function logout() {
    setOperation('logout');
    setStatus({ text: '', error: false });
    try {
      await api('/auth/session', { method: 'DELETE' });
      window.location.replace(loginPath('/'));
    } catch (error) {
      setStatus({ text: error.message, error: true });
      setOperation('');
    }
  }

  return (
    <main className="profile-page">
      <header className="profile-header">
        <span className="avatar-large" aria-hidden="true">
          {picture && avatarFailed !== picture
            ? <img src={picture} alt="" referrerPolicy="no-referrer" onError={() => setAvatarFailed(picture)} />
            : profile.nickname.slice(0, 1).toUpperCase()}
        </span>
        <h1>{profile.nickname}</h1>
      </header>
      <div className="profile-content">
        <section className="profile-panel profile-characters" aria-labelledby="profile-characters">
          <header className="collection-heading">
            <h2 id="profile-characters">Мои персонажи</h2>
            <Link className="btn-primary" to="/create_character">Создать персонажа</Link>
          </header>
          <CharacterList />
        </section>
        <section className="profile-panel personal-data">
          <h2>Личные данные</h2>
          <form onSubmit={save}>
            <div className="input-group">
              <label htmlFor="profile-nickname">Имя в профиле</label>
              <input id="profile-nickname" value={nickname} minLength={2} maxLength={40} required
                onChange={event => setNickname(event.target.value)} disabled={Boolean(operation)} />
            </div>
            <div className="input-group">
              <label htmlFor="profile-email">Электронная почта</label>
              <input id="profile-email" type="email" value={profile.email} readOnly />
            </div>
            <div className="input-group">
              <label htmlFor="profile-avatar">Аватарка</label>
              <input id="profile-avatar" className="avatar-input" type="file" accept={avatarTypes.join(',')}
                aria-describedby="avatar-help" onChange={selectAvatar} disabled={Boolean(operation)} />
              <small id="avatar-help" className="collection-muted">JPG, PNG или WebP, до 8 МБ</small>
              {operation === 'prepare' && <p role="status">Готовим изображение…</p>}
              {avatar && (
                <div className="avatar-preview">
                  <img src={avatar.preview} alt="Предпросмотр аватарки" />
                  <span title={avatar.name}>{avatar.name}</span>
                  <button className="avatar-reset" type="button" disabled={Boolean(operation)} onClick={() => setAvatar(null)}>
                    Отменить
                  </button>
                </div>
              )}
            </div>
            <button type="submit" className="btn-primary" disabled={Boolean(operation)}>
              {operation === 'save' ? 'Сохраняем…' : 'Сохранить профиль'}
            </button>
          </form>
          {status.text && <p className="form-status" role={status.error ? 'alert' : 'status'}>{status.text}</p>}
          <button type="button" className="btn-secondary profile-logout" disabled={Boolean(operation)} onClick={logout}>
            {operation === 'logout' ? 'Выходим…' : 'Выйти из аккаунта'}
          </button>
        </section>
      </div>
    </main>
  );
}
