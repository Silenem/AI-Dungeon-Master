import { Link } from 'react-router-dom';
import { useResource } from './useResource.js';
import './MyCharacters.css';

export default function MyCharacters() {
  const { data: characters, error } = useResource('/characters');
  return (
    <main className="game-page mc-page mc-frame">
      <header className="game-heading">
        <h1 className="mc-title">Мои персонажи</h1>
        <Link className="mc-btn mc-btn--top" to="/create_character">Создать персонажа</Link>
      </header>
      {error && <p role="alert">{error}</p>}
      {!characters && !error && <p role="status">Загружаем персонажей…</p>}
      {characters?.length === 0 && <p className="mc-muted">Сохранённых персонажей пока нет.</p>}
      {characters?.length > 0 && (
        <ul className="game-list">
          {characters.map(character => (
            <li className="game-card" key={character.id}>
              <div>
                <h2><Link to={'/characters/' + character.id}>{character.name}</Link></h2>
                <p className="mc-muted">{character.class_name} · {character.level} ур. · {character.max_hp} HP</p>
              </div>
              <Link className="mc-btn mc-btn--ghost" to={'/characters/' + character.id}>Лист персонажа</Link>
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
