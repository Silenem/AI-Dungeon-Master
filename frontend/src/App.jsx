import { useEffect, useState } from 'react';
import { Link, Navigate, NavLink, Outlet, Route, Routes } from 'react-router-dom';
import AccountProfile from './AccountProfile.jsx';
import CreateCharacter from './CreateCharacter.jsx';
import MyCharacters from './MyCharacters.jsx';
import CharacterDetails from './CharacterDetails.jsx';
import StorySelect from './StorySelect.jsx';
import AdventureCharacterSelect from './AdventureCharacterSelect.jsx';
import SavedAdventure from './SavedAdventure.jsx';
import MyAdventures from './MyAdventures.jsx';
import { loginPath } from './api.js';
import { useResource } from './useResource.js';
import './App.css';

function AuthRedirect() {
  useEffect(() => {
    window.location.replace('/auth/index.html' + window.location.search);
  }, []);
  return null;
}

function AccountLayout() {
  const [theme, setTheme] = useState('dark');
  const [updatedProfile, setProfile] = useState(null);
  const { data, error } = useResource('/me');
  const profile = updatedProfile || data;
  return (
    <div className={`app-container ${theme}`}>
      <div className="background-layer" />
      {profile ? (
        <>
          <nav className="top-nav" aria-label="Главное меню">
            <div className="nav-links">
              <Link className="logo" to="/">✦ AI Dungeon Master</Link>
              <NavLink to="/my_characters">Мои персонажи</NavLink>
              <NavLink to="/stories">Приключения</NavLink>
              <NavLink to="/my_adventures">Мои прохождения</NavLink>
            </div>
            <div className="nav-actions">
              <button type="button" className="theme-toggle" onClick={() => setTheme(current => current === 'dark' ? 'light' : 'dark')}>
                {theme === 'dark' ? '☀ Светлая тема' : '☾ Тёмная тема'}
              </button>
              <NavLink className="user-tag" to="/profile">{profile.nickname}</NavLink>
            </div>
          </nav>
          <Outlet context={{ profile, setProfile }} />
        </>
      ) : (
        <main className="profile-page">
          {error ? <><p role="alert">{error}</p><a href={loginPath()}>Перейти ко входу</a></> : <p role="status">Загружаем профиль…</p>}
        </main>
      )}
    </div>
  );
}

function PageNotFound() {
  return (
    <main className="profile-page">
      <h1>Страница не найдена</h1>
      <Link to="/">Вернуться в профиль</Link>
    </main>
  );
}

export default function App() {
  return (
    <Routes>
      <Route path="/auth" element={<AuthRedirect />} />
      <Route element={<AccountLayout />}>
        <Route index element={<AccountProfile />} />
        <Route path="/profile" element={<AccountProfile />} />
        <Route path="/my_characters" element={<MyCharacters />} />
        <Route path="/characters" element={<Navigate to="/my_characters" replace />} />
        <Route path="/create_character" element={<CreateCharacter />} />
        <Route path="/characters/new" element={<CreateCharacter />} />
        <Route path="/characters/:id" element={<CharacterDetails />} />
        <Route path="/stories" element={<StorySelect />} />
        <Route path="/stories/characters" element={<AdventureCharacterSelect />} />
        <Route path="/my_adventures" element={<MyAdventures />} />
        <Route path="/play" element={<Navigate to="/stories" replace />} />
        <Route path="/play/:id" element={<SavedAdventure />} />
        <Route path="*" element={<PageNotFound />} />
      </Route>
    </Routes>
  );
}
