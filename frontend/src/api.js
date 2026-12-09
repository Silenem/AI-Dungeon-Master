export const STAT_LABELS = {
  strength: 'Сила',
  dexterity: 'Ловкость',
  willpower: 'Воля',
  constitution: 'Телосложение',
};

export function loginPath(next = window.location.pathname + window.location.search) {
  return '/auth/index.html?' + new URLSearchParams({ mode: 'login', next });
}

export function adventureCharacterPath(params) {
  const query = new URLSearchParams(params).toString();
  return '/stories/characters' + (query ? '?' + query : '');
}

function apiFailure(message, status) {
  const failure = new Error(message || 'Не удалось связаться с сервером.');
  failure.status = status;
  return failure;
}

async function request(path, { method = 'GET', signal, body, accept } = {}) {
  const form = body instanceof FormData;
  const response = await fetch('/api' + path, {
    method,
    signal,
    headers: {
      ...(accept && { Accept: accept }),
      ...(body !== undefined && !form && { 'Content-Type': 'application/json' }),
    },
    body: form ? body : JSON.stringify(body),
  });
  if (response.status === 401 && !signal?.aborted) {
    window.location.replace(loginPath());
  }
  if (!response.ok) {
    const error = await response.json().catch(() => null);
    throw apiFailure(error?.error, response.status);
  }
  return response;
}

export async function api(path, options) {
  const response = await request(path, options);
  return response.status === 204 ? null : response.json();
}

export async function streamTurn(path, body, { signal, onDelta }) {
  const response = await request(path, { method: 'POST', signal, body, accept: 'text/event-stream' });
  if (!response.headers.get('Content-Type')?.toLowerCase().startsWith('text/event-stream')) {
    return response.json();
  }

  const interrupted = 'Ответ прервался. Повтори отправку хода.';
  if (!response.body) throw new Error(interrupted);
  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';
  try {
    for (;;) {
      const { done, value } = await reader.read();
      buffer += decoder.decode(value, { stream: !done });
      let end = buffer.match(/\r?\n\r?\n/);
      while (end) {
        const lines = buffer.slice(0, end.index).split(/\r?\n/);
        buffer = buffer.slice(end.index + end[0].length);
        const event = lines.find(line => line.startsWith('event:'))?.slice(6).trim();
        const data = lines.filter(line => line.startsWith('data:')).map(line => line.slice(5)).join('\n');
        if (data) {
          const payload = JSON.parse(data);
          if (event === 'final') return payload;
          if (event === 'error') throw apiFailure(payload.message, payload.status);
          if (event === 'delta' && typeof payload.text === 'string') onDelta(payload.text);
        }
        end = buffer.match(/\r?\n\r?\n/);
      }
      if (done) throw new Error(interrupted);
    }
  } catch (failure) {
    if (failure instanceof SyntaxError || failure instanceof TypeError) {
      throw new Error(interrupted, { cause: failure });
    }
    throw failure;
  } finally {
    reader.cancel().catch(() => {});
    reader.releaseLock();
  }
}
