export const STAT_LABELS = {
  strength: 'Сила',
  dexterity: 'Ловкость',
  willpower: 'Воля',
  constitution: 'Телосложение',
};

export function loginPath(next = window.location.pathname + window.location.search) {
  return '/auth/index.html?' + new URLSearchParams({ mode: 'login', next });
}

export async function api(path, { method = 'GET', signal, body } = {}) {
  const response = await fetch('/api' + path, {
    method,
    signal,
    ...(body === undefined ? {} : {
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    }),
  });
  if (response.status === 401 && !signal?.aborted) {
    window.location.replace(loginPath());
  }
  if (!response.ok) {
    const error = await response.json().catch(() => null);
    const failure = new Error(error?.error || 'Не удалось связаться с сервером.');
    failure.status = response.status;
    throw failure;
  }
  return response.status === 204 ? null : response.json();
}
