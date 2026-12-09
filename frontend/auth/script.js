async function authenticateUser({ username, email, password }, isLoginMode) {
  const action = isLoginMode ? 'login' : 'register';
  const response = await fetch(`/api/auth/${action}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password, ...(isLoginMode ? {} : { nickname: username }) }),
  });
  if (!response.ok) {
    const failure = await response.json().catch(() => null);
    throw new Error(failure?.error ?? 'Не удалось связаться с сервером.');
  }
}

document.addEventListener('DOMContentLoaded', () => {
  const authForm = document.getElementById('authForm');
  const nameGroup = document.getElementById('nameGroup');
  const usernameInput = document.getElementById('username');
  const emailInput = document.getElementById('email');
  const passwordInput = document.getElementById('password');
  const togglePasswordBtn = document.getElementById('togglePassword');

  const cardEyebrow = document.getElementById('cardEyebrow');
  const cardTitle = document.getElementById('cardTitle');
  const submitBtn = document.getElementById('submitBtn');
  const submitBtnText = document.getElementById('submitBtnText');
  const switchPrompt = document.getElementById('switchPrompt');
  const switchModeBtn = document.getElementById('switchModeBtn');
  const headerAuthBtn = document.getElementById('headerAuthBtn');
  const apiStatus = document.getElementById('apiStatus');

  const themeToggle = document.getElementById('themeToggle');
  const themeText = document.getElementById('themeText');
  const themeIcon = document.getElementById('themeIcon');

  let isLoginMode = false;

  // Переключение темы (Тёмная / Светлая)
  themeToggle.addEventListener('click', () => {
    const isLight = document.body.classList.toggle('light-theme');
    themeText.textContent = isLight ? 'Тёмная тема' : 'Светлая тема';
    themeIcon.textContent = isLight ? '🌙' : '☀️';
  });

  // Показать / скрыть пароль
  togglePasswordBtn.addEventListener('click', () => {
    const isPassword = passwordInput.type === 'password';
    passwordInput.type = isPassword ? 'text' : 'password';
  });

  // Переключение режима «Создать аккаунт» / «Войти»
  function toggleAuthMode(forceLogin) {
    isLoginMode = typeof forceLogin === 'boolean' ? forceLogin : !isLoginMode;
    apiStatus.hidden = true;

    if (isLoginMode) {
      nameGroup.style.display = 'none';
      usernameInput.removeAttribute('required');
      cardEyebrow.textContent = 'С ВОЗВРАЩЕНИЕМ, ГЕРОЙ';
      cardTitle.textContent = 'Войти в мир';
      submitBtnText.textContent = 'Войти';
      switchPrompt.textContent = 'Ещё нет аккаунта?';
      switchModeBtn.textContent = 'Создать';
    } else {
      nameGroup.style.display = 'flex';
      usernameInput.setAttribute('required', 'true');
      cardEyebrow.textContent = 'ДОБРО ПОЖАЛОВАТЬ, ПУТНИК';
      cardTitle.textContent = 'Создать аккаунт';
      submitBtnText.textContent = 'Создать аккаунт';
      switchPrompt.textContent = 'Уже есть аккаунт?';
      switchModeBtn.textContent = 'Войти';
    }
  }

  switchModeBtn.addEventListener('click', () => toggleAuthMode());
  headerAuthBtn.addEventListener('click', () => toggleAuthMode(true));
  const params = new URLSearchParams(window.location.search);
  const next = returnPath(params.get('next'));
  const createCharacter = new URL('/create_character?onboarding=1', window.location.origin);
  const destination = new URL(next, window.location.origin);
  if (['/stories', '/create_character', '/characters/new'].includes(destination.pathname) &&
      destination.searchParams.get('scenario')) {
    createCharacter.searchParams.set('scenario', destination.searchParams.get('scenario'));
  }
  let newAccountEmail = '';
  if (params.get('mode') === 'login') {
    toggleAuthMode(true);
  }

  // Отправка формы через API
  authForm.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (submitBtn.disabled) return;
    apiStatus.hidden = true;
    apiStatus.classList.remove('error');

    const username = usernameInput.value.trim();
    const email = emailInput.value.trim();
    const password = passwordInput.value;

    // Простая валидация
    if (!isLoginMode && username.length < 2) {
      showStatus('Укажите имя аккаунта (минимум 2 символа).', true);
      return;
    }
    if (!email.includes('@')) {
      showStatus('Введите корректный адрес электронной почты.', true);
      return;
    }
    if ([...password].length < 8 || new TextEncoder().encode(password).length > 72) {
      showStatus('Пароль должен содержать не менее 8 символов и занимать не более 72 байт.', true);
      return;
    }

    submitBtn.disabled = true;
    switchModeBtn.disabled = true;
    headerAuthBtn.disabled = true;
    submitBtnText.textContent = 'Связь с Мастером...';

    try {
      await authenticateUser({ username, email, password }, isLoginMode);
      if (!isLoginMode) {
        newAccountEmail = email.toLowerCase();
        await authenticateUser({ email, password }, true);
      }
      window.location.replace(newAccountEmail === email.toLowerCase() ? createCharacter.pathname + createCharacter.search : next);
    } catch (error) {
      if (!isLoginMode && newAccountEmail === email.toLowerCase()) {
        toggleAuthMode(true);
        passwordInput.value = '';
        passwordInput.focus();
        showStatus('Аккаунт создан. Войдите, чтобы создать персонажа.', false);
      } else {
        showStatus(error.message, true);
      }
      submitBtn.disabled = false;
      switchModeBtn.disabled = false;
      headerAuthBtn.disabled = false;
      submitBtnText.textContent = isLoginMode ? 'Войти' : 'Создать аккаунт';
    }
  });

  function showStatus(message, isError) {
    apiStatus.textContent = message;
    apiStatus.classList.toggle('error', isError);
    apiStatus.hidden = false;
  }
});

function returnPath(value) {
  if (!value?.startsWith('/') || value.startsWith('//') || value.includes('\\')) return '/';
  try {
    const url = new URL(value, window.location.origin);
    if (url.origin === window.location.origin && !/^\/auth(?:\/|$)/i.test(url.pathname)) {
      return url.pathname + url.search + url.hash;
    }
  } catch {
    // Некорректный адрес возврата ведёт к профилю.
  }
  return '/';
}
