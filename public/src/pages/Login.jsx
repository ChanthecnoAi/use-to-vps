import { useState } from "react";
import { AlertCircle, KeyRound, LoaderCircle } from "lucide-react";
import { apiFetch, readError } from "../lib/api";

function Login({ onSuccess }) {
  const [token, setToken] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const submit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError("");

    try {
      const response = await apiFetch("/api/login", {
        method: "POST",
        body: JSON.stringify({ token }),
      });

      if (!response.ok) {
        setError(await readError(response, "Login gagal."));
        return;
      }

      setToken("");
      onSuccess();
    } catch {
      setError("Tidak dapat terhubung ke server.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#080d18] text-white flex items-center justify-center p-6">
      <form
        onSubmit={submit}
        className="w-full max-w-sm bg-[#111a2a] border border-[#263247] rounded-2xl p-7 shadow-2xl"
      >
        <div className="w-12 h-12 rounded-xl bg-blue-500/10 flex items-center justify-center mb-5">
          <KeyRound size={22} className="text-blue-400" />
        </div>

        <h1 className="text-lg font-semibold">UseTo VPS</h1>
        <p className="text-xs text-slate-500 mt-2 mb-6">
          Masukkan ADMIN_TOKEN dari file .env server.
        </p>

        <input
          type="password"
          value={token}
          onChange={(e) => setToken(e.target.value)}
          placeholder="Admin token"
          autoComplete="current-password"
          autoFocus
          required
          className="w-full bg-[#0b1220] border border-[#263247] rounded-lg px-3 py-3 text-sm outline-none focus:border-blue-500"
        />

        {error && (
          <div className="mt-4 flex items-center gap-2 text-xs text-red-400">
            <AlertCircle size={15} />
            {error}
          </div>
        )}

        <button
          type="submit"
          disabled={loading || !token}
          className="mt-6 w-full flex items-center justify-center gap-2 px-4 py-3 rounded-lg bg-blue-600 hover:bg-blue-500 text-sm font-medium disabled:opacity-40 transition"
        >
          {loading && <LoaderCircle size={16} className="animate-spin" />}
          Masuk
        </button>
      </form>
    </div>
  );
}

export default Login;
