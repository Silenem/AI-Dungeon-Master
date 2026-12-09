import { useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { adventureCharacterPath, api, STAT_LABELS } from './api.js';
import CharacterSheet from './CharacterSheet.jsx';
import { useResource } from './useResource.js';
import './CreateCharacter.css';

export default function CreateCharacter() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const scenarioId = params.get('scenario');
  const planAdventure = params.has('onboarding') || Boolean(scenarioId);
  const adventureParams = new URLSearchParams(scenarioId ? { scenario: scenarioId } : {});
  const cancelPath = scenarioId ? adventureCharacterPath(adventureParams) : '/my_characters';
  const { data: classes, error: loadError } = useResource('/classes');
  const [name, setName] = useState('');
  const [classId, setClassId] = useState('');
  const [backstory, setBackstory] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const selected = classes?.find(entry => entry.id === classId) || classes?.[0];

  async function create(event) {
    event.preventDefault();
    if (!selected || saving) return;
    setError('');
    if (!name.trim()) {
      setError('Введите имя персонажа.');
      return;
    }
    setSaving(true);
    try {
      const character = await api('/characters', {
        method: 'POST',
        body: { name: name.trim(), class_id: selected.id, backstory },
      });
      if (planAdventure) {
        adventureParams.set('character', character.id);
        navigate(adventureCharacterPath(adventureParams), { replace: true });
      } else {
        navigate('/characters/' + character.id, { replace: true });
      }
    } catch (failure) {
      setError(failure.message);
      setSaving(false);
    }
  }

  return (
    <main className="game-page cc-page cc-frame">
      <form className="cc-main" onSubmit={create}>
        <h1 className="cc-title">Создание персонажа</h1>
        <label className="cc-label" htmlFor="character-name">Имя персонажа</label>
        <input id="character-name" className="cc-input" value={name} maxLength={60} required
          onChange={event => setName(event.target.value)} disabled={saving} />

        <h2 className="cc-h2">Класс</h2>
        {!classes && !loadError && <p role="status">Загружаем классы…</p>}
        {loadError && <p role="alert">{loadError}</p>}
        {classes?.length === 0 && <p role="status">Пока нет доступных классов.</p>}
        <div className="cc-classes">
          {classes?.map(entry => (
            <button type="button" key={entry.id}
              className={`cc-class ${entry.id === selected?.id ? 'cc-class--active' : ''}`}
              aria-pressed={entry.id === selected?.id} disabled={saving} onClick={() => setClassId(entry.id)}>
              <span className="cc-class__title">{entry.name}</span>
              <span className="cc-class__desc">
                {Object.entries(STAT_LABELS).filter(([key]) => entry.stats[key] > 10)
                  .map(([key, label]) => `${label} +${entry.stats[key] - 10}`).join(' · ')}
              </span>
            </button>
          ))}
        </div>

        <label className="cc-label" htmlFor="character-backstory">Предыстория <span className="cc-muted">· необязательно</span></label>
        <textarea id="character-backstory" className="cc-input cc-textarea" value={backstory} rows={4} maxLength={2000}
          onChange={event => setBackstory(event.target.value)} disabled={saving} />
        {error && <p className="form-status" role="alert">{error}</p>}

        <div className="cc-actions">
          <button type="submit" className="cc-btn" disabled={!selected || saving}>
            {saving ? 'Сохраняем…' : 'Создать персонажа'}
          </button>
          <Link className="cc-cancel" to={cancelPath}>Отмена</Link>
        </div>
      </form>
      {selected && <CharacterSheet character={{ ...selected, name: name.trim() || 'Без имени' }} className={selected.name} />}
    </main>
  );
}
