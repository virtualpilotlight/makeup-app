import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { api } from "./api.js";
import Products from "./Products.jsx";
import Looks from "./Looks.jsx";
import Login from "./Login.jsx";
import "./styles.css";

function Home({ user, signOut }) {
  const [tab, setTab] = useState("products");
  const [products, setProducts] = useState([]);
  const [looks, setLooks] = useState([]);
  const [query, setQuery] = useState("");
  const [error, setError] = useState("");

  async function reload() {
    try {
      const [p, l] = await Promise.all([api("/products"), api("/looks")]);
      setProducts(p);
      setLooks(l);
      setError("");
    } catch (err) {
      if (err.status === 401) return signOut();
      setError(err.message);
    }
  }
  useEffect(() => { reload(); }, []);

  // run an action, then refresh; report errors in one place
  async function run(action) {
    try {
      await action();
      await reload();
      return true;
    } catch (err) {
      if (err.status === 401) signOut();
      else setError(err.message);
      return false;
    }
  }

  const q = query.trim().toLowerCase();
  const shown = products.filter((p) =>
    [p.name, p.brand, p.type, p.subtype, p.color, p.scent, p.notes, p.ingredients, ...Object.values(p.details)]
      .join(" ").toLowerCase().includes(q));

  return (
    <main>
      <header>
        <h1>MakeupDB</h1>
        <nav>
          {["products", "looks"].map((t) => (
            <button key={t} className={tab === t ? "active" : ""} onClick={() => setTab(t)}>{t}</button>
          ))}
        </nav>
        <div className="account">
          <span className="muted">{user.username}</span>
          <button className="quiet" onClick={async () => { await api("/logout", { method: "POST" }).catch(() => {}); signOut(); }}>
            log out
          </button>
        </div>
      </header>
      {error && <p className="error" role="alert">{error}</p>}
      {tab === "products" ? (
        <Products products={shown} query={query} setQuery={setQuery} run={run} />
      ) : (
        <Looks looks={looks} products={products} run={run} />
      )}
    </main>
  );
}

function App() {
  const [user, setUser] = useState(undefined); // undefined while checking

  useEffect(() => { api("/me").then(setUser).catch(() => setUser(null)); }, []);

  if (user === undefined) return null;
  if (user === null) return <Login onLogin={setUser} />;
  // the key throws away one user's data before showing another's
  return <Home key={user.username} user={user} signOut={() => setUser(null)} />;
}

createRoot(document.getElementById("app")).render(<App />);
