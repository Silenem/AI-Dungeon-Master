import { STAT_LABELS } from './api.js';
import './CreateCharacter.css';

export default function CharacterSheet({ character, className }) {
  return (
    <aside className="cc-sheet" aria-label="Лист персонажа">
      <div className="cc-sheet__hero">
        <div>
          <h2 className="cc-sheet__name">{character.name}</h2>
          <div className="cc-muted">{className} · {character.level || 1} ур.</div>
        </div>
      </div>
      <dl className="cc-stats">
        {Object.entries(STAT_LABELS).map(([key, label]) => (
          <div key={key}><dt className="cc-muted">{label}</dt><dd className="cc-stats__val">{character.stats[key]}</dd></div>
        ))}
      </dl>
      <dl className="sheet-defenses">
        <div><dt>Максимум хитов</dt><dd>{character.max_hp}</dd></div>
        <div><dt>Стартовый КД</dt><dd>{character.armor_class}</dd></div>
      </dl>
      <h3 className="cc-sheet__h3">Стартовое снаряжение</h3>
      {character.starting_gear.length ? (
        <ul className="cc-gear">
          {character.starting_gear.map((item, index) => (
            <li key={item.item_def_id + '-' + index}>{item.name}{item.quantity > 1 && ` × ${item.quantity}`}</li>
          ))}
        </ul>
      ) : <p className="cc-muted">Инвентарь пуст</p>}
    </aside>
  );
}
