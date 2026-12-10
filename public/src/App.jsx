import { BrowserRouter, Routes, Route } from "react-router-dom";
import Sidebar from "./components/Sidebar";
import Dashboard from "./pages/Dashboard";
import Project from "./pages/Project";

function App() {
  return (
    <BrowserRouter>
      <Sidebar />
      <main className="ml-[212px] min-h-screen min-w-0">
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="/project" element={<Project />} />
        </Routes>
      </main>
    </BrowserRouter>
  );
}

export default App;
