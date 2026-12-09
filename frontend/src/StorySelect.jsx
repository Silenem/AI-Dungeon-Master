import { Link, Navigate, useSearchParams } from 'react-router-dom';
import { adventureCharacterPath } from './api.js';
import { useResource } from './useResource.js';

export default function StorySelect() {
  const [params] = useSearchParams();
  const { data: scenarios, error } = useResource('/scenarios');
  const scenario = scenarios?.[0];

  if (params.has('scenario') || params.has('character')) {
    return <Navigate to={adventureCharacterPath(params)} replace />;
  }

  return (
    <main className="profile-page">
      {error && <p role="alert">{error}</p>}
      {!scenarios && !error && <p role="status">Загружаем приключения…</p>}
      {scenarios?.length === 0 && <p>Пока нет доступных приключений.</p>}
      {scenario && (
        <section className="profile-panel story-preview">
          <h1>{scenario.title}</h1>
          <p>{scenario.description}</p>
          <Link className="btn-primary" to={adventureCharacterPath({ scenario: scenario.id })}>Начать</Link>
        </section>
      )}
    </main>
  );
}
