import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { api } from './api.js';
import { useResource } from './useResource.js';

const storyStatus = { active: 'Сохранено', completed: 'Завершено', failed: 'Прервано' };

function AdventureConfirmation({ scenario, hero, onDismiss }) {
  const dialog = useRef(null);
  const [starting, setStarting] = useState(false);
  const [startError, setStartError] = useState('');
  const request = useRef(null);
  const navigate = useNavigate();

  useEffect(() => {
    if (!dialog.current.open) dialog.current.showModal();
  }, []);

  async function start(event) {
    event.preventDefault();
    if (starting) return;
    request.current ??= { character_id: hero.id, session_id: crypto.randomUUID(), scenario_id: scenario.id };
    setStarting(true);
    setStartError('');
    try {
      const session = await api('/sessions', { method: 'POST', body: request.current });
      navigate('/play/' + session.id, { replace: true });
    } catch (failure) {
      setStartError(failure.message);
      setStarting(false);
    }
  }

  return (
    <dialog ref={dialog} className="adventure-confirmation"
      aria-labelledby="adventure-confirmation-title" aria-describedby="adventure-confirmation-copy"
      onCancel={event => {
        event.preventDefault();
        if (!starting) onDismiss();
      }}>
      <form onSubmit={start}>
        <h2 id="adventure-confirmation-title">Начать приключение?</h2>
        <p id="adventure-confirmation-copy">
          Хотите войти в «{scenario.title}» с персонажем «{hero.name}»?
        </p>
        {startError && <p role="alert">{startError}</p>}
        <div className="page-actions">
          <button type="submit" className="btn-primary" disabled={starting}>
            {starting ? 'Открываем…' : 'Войти в приключение'}
          </button>
          <button type="button" className="btn-secondary" disabled={starting} onClick={onDismiss}>Позже</button>
        </div>
      </form>
    </dialog>
  );
}

export default function StorySelect() {
  const { data: sessions, error } = useResource('/sessions');
  const { data: characters, error: charactersError } = useResource('/characters');
  const { data: scenarios, error: scenarioError } = useResource('/scenarios');
  const [params, setParams] = useSearchParams();
  const scenarioId = params.get('scenario');
  const characterId = params.get('character');
  const scenario = scenarioId ? scenarios?.find(entry => entry.id === scenarioId) : scenarios?.[0];
  const hero = characters?.find(entry => entry.id === characterId);

  function choose(character) {
    const selection = new URLSearchParams(params);
    if (character) {
      selection.set('scenario', scenario.id);
      selection.set('character', character);
    } else {
      selection.delete('character');
    }
    setParams(selection, { replace: true });
  }

  return (
    <main className="profile-page">
      <h1>Мои приключения</h1>
      {scenario && <section className="profile-panel story-preview">
        <h2>{scenario.title}</h2>
        <p>{scenario.description}</p>
        {!characters && !charactersError && <p role="status">Загружаем персонажей…</p>}
        {characters?.length > 0 && (
          <>
            <h3 id="adventure-character-list-title">Кем играть?</h3>
            <ul className="game-list adventure-character-list" aria-labelledby="adventure-character-list-title">
              {characters.map(character => (
                <li className="game-card" key={character.id}>
                  <div>
                    <strong>{character.name}</strong>
                    <p>{character.class_name} · {character.level} ур.</p>
                  </div>
                  <button type="button" className="btn-primary" onClick={() => choose(character.id)}
                    aria-label={'Выбрать персонажа ' + character.name}>Выбрать</button>
                </li>
              ))}
            </ul>
          </>
        )}
        {characters && <Link className={characters.length ? 'btn-secondary' : 'btn-primary'}
          to={'/create_character?' + new URLSearchParams({ scenario: scenario.id })}>Создать персонажа</Link>}
        {charactersError && <p role="alert">{charactersError}</p>}
        {characters && characterId && !hero && <p role="alert">Персонаж недоступен. Выберите другого из списка.</p>}
      </section>}
      {scenario && hero && <AdventureConfirmation key={scenario.id + ':' + hero.id} scenario={scenario} hero={hero} onDismiss={() => choose(null)} />}
      {scenarioError && <p role="alert">{scenarioError}</p>}
      {scenarios && scenarioId && !scenario && <p role="alert">Приключение недоступно. <Link to="/stories">К приключениям</Link></p>}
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
