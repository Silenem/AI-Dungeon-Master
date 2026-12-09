import { Link } from 'react-router-dom';
import { useResource } from './useResource.js';

const storyStatus = { active: 'В процессе', completed: 'Завершено', failed: 'Прервано' };
const savedDate = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'medium', timeStyle: 'short' });

export default function MyAdventures() {
  const { data: sessions, error } = useResource('/sessions');

  return (
    <main className="profile-page">
      <header className="collection-heading">
        <h1>Мои прохождения</h1>
        <Link className="btn-primary" to="/stories">Начать приключение</Link>
      </header>
      {error && <p role="alert">{error}</p>}
      {!sessions && !error && <p role="status">Загружаем прохождения…</p>}
      {sessions?.length === 0 && <p className="collection-empty">У тебя пока нет сохранённых прохождений.</p>}
      {sessions?.length > 0 && (
        <ul className="game-list">
          {sessions.map(session => (
            <li className="game-card saved-game-card" key={session.id}>
              <div className="saved-game-copy">
                <h2>{session.scenario_title || 'Сохранённое приключение'}</h2>
                <p className="collection-muted">
                  {session.character_name} · <time dateTime={session.last_played_at}>{savedDate.format(new Date(session.last_played_at))}</time>
                </p>
              </div>
              <div className="saved-game-actions">
                <span className="saved-game-status">{storyStatus[session.status] || 'Сохранено'}</span>
                <Link className="btn-primary" to={'/play/' + session.id}>
                  {session.status === 'active' ? 'Продолжить' : 'Открыть сохранение'}
                </Link>
              </div>
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
