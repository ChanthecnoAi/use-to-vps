import { useCallback, useEffect, useState } from "react";
import { BrowserRouter, Routes, Route } from "react-router-dom";
import { LoaderCircle } from "lucide-react";
import Sidebar from "./components/Sidebar";
import Dashboard from "./pages/Dashboard";
import Project from "./pages/Project";
import Login from "./pages/Login";
import { apiFetch } from "./lib/api";

function App() {
  const [session, setSession] = useState("checking");

  useEffect(() => {
    const markLoggedOut = () => setSession("out");
    window.addEventListener("uvps:unauthorized", markLoggedOut);

    apiFetch("/api/session")
      .then((response) => setSession(response.ok ? "in" : "out"))
      .catch(() => setSession("out"));

    return () => window.removeEventListener("uvps:unauthorized", markLoggedOut);
  }, []);

  const logout = useCallback(async () => {
    try {
      await apiFetch("/api/logout", { method: "POST" });
    } finally {
      setSession("out");
    }
  }, []);

  if (session === "checking") {
    return (
      <div className="min-h-screen bg-[#080d18] flex items-center justify-center">
        <LoaderCircle size={28} className="animate-spin text-blue-400" />
      </div>
    );
  }

  if (session === "out") {
    return <Login onSuccess={() => setSession("in")} />;
  }

  return (
    <BrowserRouter>
      <Sidebar onLogout={logout} />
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
