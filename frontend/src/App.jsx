import { Routes, Route } from 'react-router-dom'
import PasteList from './pages/PasteList'
import PasteDetail from './pages/PasteDetail'
import CreatePaste from './pages/CreatePaste'

export default function App() {
  return (
    <div className="min-h-[100dvh] flex flex-col" style={{ background: '#fff', color: '#171717' }}>
      <main className="flex-1 w-full max-w-5xl mx-auto px-4 sm:px-6 py-8 sm:py-10">
        <Routes>
          <Route path="/" element={<PasteList />} />
          <Route path="/new" element={<CreatePaste />} />
          <Route path="/pastes/:id" element={<PasteDetail />} />
        </Routes>
      </main>
    </div>
  )
}
