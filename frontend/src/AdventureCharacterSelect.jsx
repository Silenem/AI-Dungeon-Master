import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { api } from './api.js';
import { useResource } from './useResource.js';
import './Adventure.css';

export default function AdventureCharacterSelect() {
  const { data: characters, error: charactersError } = useResource('/characters');
  const { data: scenarios, error: scenarioError } = useResource('/scenarios');
  const [params] = useSearchParams();
  const scenarioId = params.get('scenario');
  const scenario = scenarioId ? scenarios?.find(entry => entry.id === scenarioId) : scenarios?.[0];
  const [pendingHero, setPendingHero] = useState('');
  const [startError, setStartError] = useState('');
  const request = useRef(null);
  const activeStart = useRef(null);
  const navigate = useNavigate();

  useEffect(() => () => activeStart.current?.abort(), []);

  async function start(characterId) {
    if (activeStart.current) return;
    if (request.current?.character_id !== characterId || request.current.scenario_id !== scenario.id) {
      request.current = { character_id: characterId, session_id: crypto.randomUUID(), scenario_id: scenario.id };
    }
    const controller = new AbortController();
    activeStart.current = controller;
    setPendingHero(characterId);
    setStartError('');
    try {
      const session = await api('/sessions', { method: 'POST', body: request.current, signal: controller.signal });
      if (!controller.signal.aborted) {
        navigate('/play/' + session.id, { replace: true });
      }
    } catch (error) {
      if (!controller.signal.aborted) {
        setStartError(error.message);
      }
    } finally {
      activeStart.current = null;
      if (!controller.signal.aborted) {
        setPendingHero('');
      }
    }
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
          {startError && <p role="alert">{startError}</p>}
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
                  <button type="button" className="btn-primary" onClick={() => start(character.id)}
                    aria-label={'Выбрать персонажа ' + character.name} disabled={Boolean(pendingHero)}>
                    {pendingHero === character.id ? 'Запускаем…' : 'Выбрать'}
                  </button>
                </li>
              ))}
            </ul>
          )}
          {characters && (
            <Link className="btn-primary" to={'/create_character?' + new URLSearchParams({ scenario: scenario.id })}>
              Создать персонажа
            </Link>
          )}
        </section>
      )}
    </main>
  );
}
