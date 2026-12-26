import React, { useState } from "react";
import { api } from "./api.js";

export default function Login({ onLogin }) {
  const [isNew, setIsNew] = useState(false);
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      onLogin(await api(isNew ? "/register" : "/login", { method: "POST", json: { username, password } }));
    } catch (err) {
      setError(err.status === 429 ? "Too many tries, wait a minute." : err.message);
      setBusy(false);
    }
  }

  return (
    <form className="card login" onSubmit={submit}>
      <h1>MakeupDB</h1>
      <label>username
        <input required autoFocus autoComplete="username" value={username} onChange={(e) => setUsername(e.target.value)} />
      </label>
      <label>password
        <input required type="password" minLength={isNew ? 8 : undefined}
          autoComplete={isNew ? "new-password" : "current-password"}
          value={password} onChange={(e) => setPassword(e.target.value)} />
      </label>
      {error && <p className="error" role="alert">{error}</p>}
      <button className="primary" disabled={busy}>{isNew ? "create account" : "log in"}</button>
      <button type="button" className="quiet" onClick={() => { setIsNew(!isNew); setError(""); }}>
        {isNew ? "I already have an account" : "new here? create an account"}
      </button>
    </form>
  );
}
