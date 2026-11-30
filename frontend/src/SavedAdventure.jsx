import { Link, useParams } from 'react-router-dom';
import { useResource } from './useResource.js';

export default function SavedAdventure() {
  const { id } = useParams();
  const { data: session, error } = useResource('/sessions/' + encodeURIComponent(id));
  const turn = session?.state?.last_turn;
  return (
    <main className="profile-page detail-copy">
      <Link to="/stories">← Мои приключения</Link>
      <h1>Сохранённое прохождение</h1>
      {error && <p role="alert">{error}</p>}
      {!session && !error && <p role="status">Загружаем прохождение…</p>}
      {session && (
        <section className="profile-panel story-preview">
          <p className="description">Ходы в этом прохождении пока недоступны.</p>
          {turn && (
            <>
              <h2>Последний ход · {turn.turn_no}</h2>
              {turn.player_input?.text && <p className="preserve-lines">{turn.player_input.text}</p>}
              <p className="preserve-lines">{turn.narration || 'Ответ Мастера ещё не сохранён.'}</p>
            </>
          )}
          <Link to={'/characters/' + session.character_id}>Лист персонажа</Link>
        </section>
      )}
    </main>
  );
}
