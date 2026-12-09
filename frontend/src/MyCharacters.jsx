import { Link } from 'react-router-dom';
import { useResource } from './useResource.js';
import './MyCharacters.css';

export function CharacterList() {
  const { data: characters, error } = useResource('/characters');
  if (error) return <p role="alert">{error}</p>;
  if (!characters) return <p role="status">Загружаем персонажей…</p>;
  if (characters.length === 0) return <p className="collection-empty">У тебя пока нет персонажей.</p>;

  return (
    <ul className="character-list">
      {characters.map(character => (
        <li key={character.id}>
          <Link className="character-tile" to={'/characters/' + character.id}>
            <span className="character-initial" aria-hidden="true">{Array.from(character.name)[0]?.toUpperCase()}</span>
            <div className="character-copy">
              <h3>{character.name}</h3>
              <p className="collection-muted">{character.class_name} · {character.level} ур.</p>
            </div>
            <span className="character-hp">{character.max_hp} HP</span>
            <span className="character-arrow" aria-hidden="true">→</span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

export default function MyCharacters() {
  return (
    <main className="profile-page">
      <header className="collection-heading">
        <h1>Мои персонажи</h1>
        <Link className="btn-primary" to="/create_character">Создать персонажа</Link>
      </header>
      <CharacterList />
    </main>
  );
}
