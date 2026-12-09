import { useEffect, useState } from 'react';
import { api } from './api.js';

export function useResource(path) {
  const [result, setResult] = useState(null);

  useEffect(() => {
    const controller = new AbortController();
    api(path, { signal: controller.signal })
      .then(data => {
        if (!controller.signal.aborted) setResult({ path, data, error: '' });
      })
      .catch(error => {
        if (!controller.signal.aborted) setResult({ path, data: null, error: error.message });
      });
    return () => controller.abort();
  }, [path]);

  return result?.path === path ? result : { data: null, error: '' };
}
