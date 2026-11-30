import { useState } from 'react';
import { Link, useOutletContext } from 'react-router-dom';
import { api, loginPath } from './api.js';

export default function AccountProfile() {
  const { profile, setProfile } = useOutletContext();
  const [nickname, setNickname] = useState(profile.nickname);
  const [avatarURL, setAvatarURL] = useState(profile.avatar_url || '');
  const [avatarFailed, setAvatarFailed] = useState('');
  const [operation, setOperation] = useState('');
  const [status, setStatus] = useState({ text: '', error: false });

  async function save(event) {
    event.preventDefault();
    setOperation('save');
    setStatus({ text: '', error: false });
    try {
      const updated = await api('/me', { method: 'PATCH', body: { nickname, avatar_url: avatarURL } });
      setProfile(updated);
      setNickname(updated.nickname);
      setAvatarURL(updated.avatar_url || '');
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
          {profile.avatar_url && avatarFailed !== profile.avatar_url
            ? <img src={profile.avatar_url} alt="" referrerPolicy="no-referrer" onError={() => setAvatarFailed(profile.avatar_url)} />
            : profile.nickname.slice(0, 1).toUpperCase()}
        </span>
        <div className="header-info">
          <span className="label">Профиль путника</span>
          <h1>{profile.nickname}</h1>
        </div>
      </header>
      <div className="profile-content">
        <div>
          <section className="profile-panel">
            <h2>Мои персонажи</h2>
            <div className="page-actions">
              <Link className="btn-primary" to="/create_character">Создать персонажа</Link>
              <Link to="/my_characters">Открыть список</Link>
            </div>
          </section>
          <section className="profile-panel">
            <h2>Мои приключения</h2>
            <Link to="/stories">Открыть прохождения</Link>
          </section>
        </div>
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
              <label htmlFor="profile-avatar">HTTPS-адрес аватарки</label>
              <input id="profile-avatar" type="url" value={avatarURL} maxLength={2048}
                onChange={event => setAvatarURL(event.target.value)} disabled={Boolean(operation)} />
            </div>
            <button type="submit" className="btn-primary" disabled={Boolean(operation)}>
              {operation === 'save' ? 'Сохраняем…' : 'Сохранить профиль'}
            </button>
          </form>
          {status.text && <p className="form-status" role={status.error ? 'alert' : 'status'}>{status.text}</p>}
          <button type="button" className="btn-secondary" disabled={Boolean(operation)} onClick={logout}>
            {operation === 'logout' ? 'Выходим…' : 'Выйти из аккаунта'}
          </button>
        </section>
      </div>
    </main>
  );
}
