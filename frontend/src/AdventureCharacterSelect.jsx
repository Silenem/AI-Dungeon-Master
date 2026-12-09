import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { api } from './api.js';
import { useResource } from './useResource.js';
import './Adventure.css';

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


export default function AdventureCharacterSelect() {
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
    <main className="profile-page detail-copy">
      <Link to="/stories">← Приключения</Link>
      <h1>Выбор персонажа</h1>
      {scenarioError && <p role="alert">{scenarioError}</p>}
      {!scenarios && !scenarioError && <p role="status">Загружаем приключение…</p>}
      {scenarios && !scenario && <p role="alert">Приключение недоступно.</p>}
      {scenario && (
        <section className="profile-panel story-preview" aria-labelledby="selection-scenario">
          <h2 id="selection-scenario">{scenario.title}</h2>
          {charactersError && <p role="alert">{charactersError}</p>}
          {!characters && !charactersError && <p role="status">Загружаем персонажей…</p>}
          {characters?.length === 0 && <p className="collection-muted">У тебя пока нет персонажей.</p>}
          {characters?.length > 0 && (
            <ul className="game-list adventure-character-list">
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
          )}
          {characters && (
            <Link className="btn-primary" to={'/create_character?' + new URLSearchParams({ scenario: scenario.id })}>
              Создать персонажа
            </Link>
          )}
          {characters && characterId && !hero && <p role="alert">Персонаж недоступен. Выбери другого из списка.</p>}
        </section>
      )}
      {scenario && hero && (
        <AdventureConfirmation key={scenario.id + ':' + hero.id} scenario={scenario} hero={hero} onDismiss={() => choose(null)} />
      )}
    </main>
  );
}
