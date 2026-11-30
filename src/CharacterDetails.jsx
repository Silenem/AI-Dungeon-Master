import { Link, useParams } from 'react-router-dom';
import CharacterSheet from './CharacterSheet.jsx';
import { useResource } from './useResource.js';

export default function CharacterDetails() {
  const { id } = useParams();
  const { data: character, error } = useResource('/characters/' + encodeURIComponent(id));
  return (
    <main className="game-page cc-page cc-frame">
      <div className="detail-copy">
        <Link to="/my_characters">← Мои персонажи</Link>
        <h1 className="cc-title">Лист персонажа</h1>
        {error && <p role="alert">{error}</p>}
        {!character && !error && <p role="status">Загружаем персонажа…</p>}
        {character?.backstory && (
          <section className="profile-panel">
            <h2>Предыстория</h2>
            <p className="preserve-lines">{character.backstory}</p>
          </section>
        )}
      </div>
      {character && <CharacterSheet character={character} className={character.class_name} />}
    </main>
  );
}
