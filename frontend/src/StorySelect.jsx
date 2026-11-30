import { Link } from 'react-router-dom';
import { useResource } from './useResource.js';

const storyStatus = { active: 'Сохранено', completed: 'Завершено', failed: 'Прервано' };

export default function StorySelect() {
  const { data: sessions, error } = useResource('/sessions');
  return (
    <main className="profile-page">
      <h1>Мои приключения</h1>
      <p className="description">Здесь можно открыть сохранённые прохождения. Запуск новых приключений пока недоступен.</p>
      {error && <p role="alert">{error}</p>}
      {!sessions && !error && <p role="status">Загружаем прохождения…</p>}
      {sessions?.length === 0 && <p>Сохранённых прохождений пока нет.</p>}
      {sessions?.length > 0 && (
        <ul className="game-list">
          {sessions.map(session => (
            <li className="game-card" key={session.id}>
              <div>
                <h2><Link to={'/play/' + session.id}>{session.character_name}</Link></h2>
                <p>{storyStatus[session.status] || session.status} · {new Date(session.last_played_at).toLocaleString('ru-RU')}</p>
              </div>
              <Link className="btn-primary" to={'/play/' + session.id}>Открыть сохранение</Link>
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
