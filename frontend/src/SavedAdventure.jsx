import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { api, STAT_LABELS, streamTurn } from './api.js';
import { useResource } from './useResource.js';
import './Adventure.css';

const rollNames = { initiative: 'Инициатива', attack: 'Атака', damage: 'Урон', healing: 'Лечение', check: 'Проверка', saving_throw: 'Спасбросок' };
const zoneNames = { adjacent: 'Вплотную', near: 'Рядом', far: 'Далеко' };

function LegacyAdventure({ session }) {
  const turn = session.state?.last_turn;
  return (
    <main className="profile-page detail-copy">
      <Link to="/my_adventures">← Мои прохождения</Link>
      <h1>Сохранённое прохождение</h1>
      <section className="profile-panel story-preview">
        <p>Это сохранение открыто для просмотра.</p>
        {turn && (
          <>
            <h2>Последний ход · {turn.turn_no}</h2>
            {turn.player_input?.text && <p className="preserve-lines">{turn.player_input.text}</p>}
            <p className="preserve-lines">{turn.narration || 'Ответ AI Dungeon Master ещё не сохранён.'}</p>
          </>
        )}
        <Link to={'/characters/' + session.character_id}>Лист персонажа</Link>
      </section>
    </main>
  );
}

function Turn({ turn, pending = false }) {
  return (
    <li className="adventure-turn">
      <p className="adventure-player"><strong>Ты</strong> {turn.text}</p>
      {pending && !turn.narration ? (
        <p className="adventure-thinking" role="status">AI Dungeon Master отвечает…</p>
      ) : (
        <p className="preserve-lines">{turn.narration}</p>
      )}
      {turn.result?.rolls?.length > 0 && (
        <ul className="adventure-rolls" aria-label="Броски этого хода">
          {turn.result.rolls.map((roll, index) => (
            <li key={index}>
              {rollNames[roll.kind] || 'Бросок'}{roll.ability && STAT_LABELS[roll.ability] ? ' · ' + STAT_LABELS[roll.ability] : ''}
              {' · d' + roll.sides + ' ' + roll.dice.join(', ') + ' → ' + roll.total}
              {roll.threshold ? ' / ' + roll.threshold : ''}
              {roll.success === true ? ' · успех' : roll.success === false ? ' · неудача' : ''}
            </li>
          ))}
        </ul>
      )}
    </li>
  );
}

function HeroState({ hero, combat, opponent, heroID }) {
  return (
    <aside className="profile-panel adventure-hero" aria-label="Состояние героя">
      <h2>Герой</h2>
      <p>Уровень {hero.level} · Хиты <strong>{hero.hp} / {hero.max_hp}</strong></p>
      <dl>
        {Object.entries(STAT_LABELS).map(([id, label]) => (
          <div key={id}><dt>{label}</dt><dd>{hero.stats[id]}</dd></div>
        ))}
      </dl>
      {hero.spell_slots?.[1] !== undefined && <p>Ячейки первого круга · {hero.spell_slots[1]}</p>}
      <h3>Инвентарь</h3>
      {hero.inventory.length ? (
        <ul>{hero.inventory.map((item, index) => <li key={item.item_def_id + index}>{item.name}{item.quantity > 1 ? ' × ' + item.quantity : ''}</li>)}</ul>
      ) : <p>Пусто</p>}
      {combat && (
        <section>
          <h3>Раунд {combat.round}</h3>
          <p>Очередь · {combat.initiative_order.map(actor => actor === heroID ? 'Герой' : opponent).join(' → ')}</p>
          <p>{zoneNames[Object.values(combat.distance_zones)[0]]} · {combat.movement_left} футов движения</p>
          <p>Основное действие · {combat.action_available ? 'доступно' : 'использовано'}</p>
          <p>Бонусное действие · {combat.bonus_action_available ? 'доступно' : 'недоступно'}</p>
        </section>
      )}
    </aside>
  );
}

function Adventure({ initial }) {
  const [session, setSession] = useState(initial);
  const [text, setText] = useState('');
  const [activity, setActivity] = useState('');
  const [error, setError] = useState('');
  const [pendingTurn, setPendingTurn] = useState(null);
  const request = useRef(null);
  const activeTurn = useRef(null);
  const followTurn = useRef(false);
  const lastTurn = useRef(null);
  const input = useRef(null);
  const navigate = useNavigate();
  const path = '/sessions/' + session.id;

  useEffect(() => {
    function saveOnExit() {
      if (!navigator.sendBeacon('/api' + path + '/save')) {
        fetch('/api' + path + '/save', { method: 'POST', keepalive: true }).catch(() => {});
      }
    }
    window.addEventListener('pagehide', saveOnExit);
    return () => {
      activeTurn.current?.abort();
      window.removeEventListener('pagehide', saveOnExit);
      saveOnExit();
    };
  }, [path]);

  useEffect(() => {
    if (followTurn.current) {
      lastTurn.current?.scrollIntoView({ block: 'nearest' });
    }
  }, [pendingTurn, session.revision]);

  async function send(action, command = '') {
    const playerText = action.trim();
    if (!playerText || activity || activeTurn.current) return;
    if (request.current?.text !== playerText || request.current?.command !== command) {
      request.current = { text: playerText, command, request_id: crypto.randomUUID(), revision: session.revision };
    }
    const controller = new AbortController();
    activeTurn.current = controller;
    followTurn.current = true;
    setPendingTurn({ text: playerText, narration: '' });
    setActivity('turn');
    setError('');
    try {
      const completed = await streamTurn(path + '/turns', request.current, {
        signal: controller.signal,
        onDelta(fragment) {
          const bottom = lastTurn.current?.getBoundingClientRect().bottom;
          followTurn.current = bottom !== undefined && bottom >= 0 && bottom <= window.innerHeight + 80;
          setPendingTurn(turn => turn ? { ...turn, narration: turn.narration + fragment } : turn);
        },
      });
      if (controller.signal.aborted) return;
      setSession(completed);
      setText('');
      request.current = null;
    } catch (failure) {
      if (controller.signal.aborted) return;
      if (failure.status === 409) {
        try {
          const current = await api(path, { signal: controller.signal });
          if (controller.signal.aborted) return;
          setSession(current);
          if (current.revision !== request.current.revision) request.current = null;
        } catch { /* The same UUID can be retried if the refresh also failed. */ }
      }
      if (!controller.signal.aborted) {
        setError(failure instanceof TypeError ? 'Связь прервалась. Повтори отправку хода.' : failure.message);
      }
    } finally {
      activeTurn.current = null;
      if (!controller.signal.aborted) {
        setPendingTurn(null);
        setActivity('');
      }
    }
  }

  async function saveAndExit() {
    if (activity) return;
    setActivity('save');
    setError('');
    try {
      await api(path + '/save', { method: 'POST' });
      navigate('/my_adventures');
    } catch (failure) {
      setError(failure.message);
      setActivity('');
    }
  }

  return (
    <main className="profile-page adventure">
      <header className="adventure-header">
        <div><h1>{session.title}</h1><p>{session.scene.title}</p></div>
        <button type="button" className="btn-secondary" disabled={!!activity} onClick={saveAndExit}>
          {activity === 'save' ? 'Сохраняем…' : 'Сохранить и выйти'}
        </button>
      </header>
      <div className="adventure-layout">
        <section className="profile-panel adventure-story" aria-label="История приключения">
          <p className="adventure-opening">{session.opening}</p>
          {(session.turns.length > 0 || pendingTurn) && (
            <ol className="adventure-transcript" start={session.turns[0]?.number || 1}>
              {session.turns.map(turn => <Turn key={turn.number} turn={turn} />)}
              {pendingTurn && <Turn key="pending" turn={pendingTurn} pending />}
            </ol>
          )}
          <div ref={lastTurn} />
          {session.ending ? (
            <section className="adventure-ending" aria-label="Финал">
              <h2>Финал</h2><p>{session.ending}</p>
            </section>
          ) : (
            <>
              {session.scene.objective && <p className="adventure-objective">{session.scene.objective}</p>}
              {session.combat ? (
                <div className="adventure-options" aria-label="Команды боя">
                  {session.scene.options.map(option => (
                    <button className="btn-secondary" type="button" disabled={!!activity} key={option.id} onClick={() => send(option.example, option.id)}>
                      {option.example}
                    </button>
                  ))}
                </div>
              ) : (
                <details>
                  <summary>Примеры действий</summary>
                  <div className="adventure-options">
                    {session.scene.options.map(option => (
                      <button className="btn-secondary" type="button" disabled={!!activity} key={option.id} onClick={() => {
                        setText(option.example);
                        input.current?.focus();
                      }}>
                        {option.example}
                      </button>
                    ))}
                  </div>
                </details>
              )}
              <form className="adventure-input" onSubmit={event => { event.preventDefault(); send(text); }}>
                <label htmlFor="player-action">Действие героя</label>
                <textarea ref={input} id="player-action" value={text} onChange={event => setText(event.target.value)} maxLength={600} rows={2} required disabled={!!activity} />
                <button type="submit" className="btn-primary" disabled={!!activity || !text.trim()}>
                  Отправить ход
                </button>
              </form>
            </>
          )}
          {error && <p role="alert">{error}</p>}
        </section>
        <HeroState hero={session.hero} combat={session.combat} opponent={session.opponent} heroID={session.character_id} />
      </div>
    </main>
  );
}

export default function SavedAdventure() {
  const { id } = useParams();
  const { data: session, error } = useResource('/sessions/' + encodeURIComponent(id));
  if (error || !session) {
    return (
      <main className="profile-page">
        <Link to="/my_adventures">← Мои прохождения</Link>
        {error ? <p role="alert">{error}</p> : <p role="status">Загружаем прохождение…</p>}
      </main>
    );
  }
  return session.scene ? <Adventure key={session.id} initial={session} /> : <LegacyAdventure session={session} />;
}
