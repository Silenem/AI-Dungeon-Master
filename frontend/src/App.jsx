import { useEffect } from 'react';
import { Route, Routes } from 'react-router-dom';
import AccountProfile from './AccountProfile.jsx';
import CreateCharacter from './CreateCharacter.jsx';
import MyCharacters from './MyCharacters.jsx';
import StorySelect from './StorySelect.jsx';

function AuthRedirect() {
  useEffect(() => {
    window.location.replace('/auth/index.html');
  }, []);
  return null;
}

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<AccountProfile />} />
      <Route path="/my_characters" element={<MyCharacters />} />
      <Route path="/create_character" element={<CreateCharacter />} />
      <Route path="/stories" element={<StorySelect />} />
      <Route path="/auth" element={<AuthRedirect />} />
      <Route path="/profile" element={<AccountProfile />} />
    </Routes>
  );
}
