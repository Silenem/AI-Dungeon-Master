import { useRef, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { api } from './api.js';
import { useResource } from './useResource.js';

const storyStatus = { active: 'Сохранено', completed: 'Завершено', failed: 'Прервано' };

export default function StorySelect() {
  const { data: sessions, error } = useResource('/sessions');
  const { data: characters, error: charactersError } = useResource('/characters');
  const { data: scenarios, error: scenarioError } = useResource('/scenarios');
  const scenario = scenarios?.[0];
  const [hero, setHero] = useState('');
  const [starting, setStarting] = useState(false);
  const [startError, setStartError] = useState('');
  const request = useRef(null);
  const navigate = useNavigate();

  async function start(event) {
    event.preventDefault();
    if (!hero || !scenario || starting) return;
    if (request.current?.character_id !== hero) {
      request.current = { character_id: hero, session_id: crypto.randomUUID(), scenario_id: scenario.id };
    }
    setStarting(true);
    setStartError('');
    try {
      const session = await api('/sessions', { method: 'POST', body: request.current });
      navigate('/play/' + session.id);
    } catch (failure) {
      setStartError(failure.message);
      setStarting(false);
    }
  }

  return (
    <main className="profile-page">
      <h1>Мои приключения</h1>
      {scenario && <section className="profile-panel story-preview">
        <h2>{scenario.title}</h2>
        <p>{scenario.description}</p>
        {characters?.length === 0 && <Link className="btn-primary" to="/characters/new">Создать персонажа</Link>}
        {characters?.length > 0 && (
          <form onSubmit={start} className="adventure-start">
            <label htmlFor="adventure-hero">Персонаж</label>
            <select id="adventure-hero" value={hero} onChange={event => setHero(event.target.value)} required disabled={starting}>
              <option value="">Выбери персонажа</option>
              {characters.map(character => <option value={character.id} key={character.id}>{character.name} · {character.class_name}</option>)}
            </select>
            <button type="submit" className="btn-primary" disabled={starting || !hero}>{starting ? 'Открываем…' : 'Начать приключение'}</button>
          </form>
        )}
        {(startError || charactersError) && <p role="alert">{startError || charactersError}</p>}
      </section>}
      {scenarioError && <p role="alert">{scenarioError}</p>}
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
              <Link className="btn-primary" to={'/play/' + session.id}>{session.status === 'active' ? 'Продолжить' : 'Открыть сохранение'}</Link>
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
