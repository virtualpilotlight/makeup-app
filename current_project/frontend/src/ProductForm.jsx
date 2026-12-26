import React, { useEffect, useRef, useState } from "react";
import { api } from "./api.js";
import { TYPES, subtypesOf, SubtypeOptions } from "./categories.jsx";

const empty = {
  name: "", brand: "", type: "lips", subtype: "", url: "", color: "", scent: "", barcode: "", ingredients: "",
  notes: "", status: "have", rating: 0, claimedHours: 0, details: {},
};

export default function ProductForm({ product, run, close }) {
  const [p, setP] = useState({ ...empty, ...product });
  const [matches, setMatches] = useState(null);
  const [sources, setSources] = useState([]);
  const [busy, setBusy] = useState("");
  const [message, setMessage] = useState("");
  const form = useRef(null);
  // "edit" may be far down the page, so bring the form into view
  useEffect(() => { form.current.scrollIntoView({ behavior: "smooth" }); }, []);

  const set = (key) => (e) => setP((old) => ({ ...old, [key]: e.target.value }));
  // lookups only fill blanks, so they never overwrite what you typed
  const fill = (found) => setP((old) => {
    const next = { ...old };
    for (const key of ["name", "brand", "color", "scent", "barcode", "ingredients", "notes", "claimedHours", "url"]) {
      if (found[key] && !next[key]) next[key] = found[key];
    }
    return next;
  });

  const term = [p.brand, p.name].filter(Boolean).join(" ");

  async function lookup(label, work) {
    setBusy(label);
    setMessage("");
    try {
      await work();
    } catch (err) {
      setMessage(err.message);
    }
    setBusy("");
  }
  const searchDatabase = () => lookup("searching the database...", async () => {
    const found = await api(`/lookup/database?q=${encodeURIComponent(p.barcode || term)}`);
    setMatches(found);
    if (found.length === 0) setMessage("Not listed in Open Beauty Facts.");
  });
  const searchAI = () => lookup("searching the web, this can take a minute...", async () => {
    const found = await api("/lookup/ai", { method: "POST", json: { query: term || p.barcode } });
    fill(found);
    setP((old) => {
      const type = !product.id && TYPES[found.type] ? found.type : old.type;
      const guess = subtypesOf(type).includes(found.subtype) ? found.subtype : "";
      return { ...old, type, subtype: old.subtype || guess };
    });
    setSources((found.sources || []).filter((u) => /^https?:\/\//.test(u)));
    setMessage("Filled in the blank fields. Check them before saving, AI can be wrong.");
  });

  async function save(e) {
    e.preventDefault();
    const fields = TYPES[p.type]?.fields ?? [];
    const body = {
      ...p,
      rating: Number(p.rating),
      claimedHours: Number(p.claimedHours),
      details: Object.fromEntries(fields.filter((f) => p.details[f]).map((f) => [f, p.details[f]])),
    };
    const ok = await run(() => api(product.id ? `/products/${product.id}` : "/products",
      { method: product.id ? "PUT" : "POST", json: body }));
    if (ok) close();
  }

  const input = (key, label, props = {}) => (
    <label>{label}<input value={p[key]} onChange={set(key)} {...props} /></label>
  );

  return (
    <form className="card editor" onSubmit={save} ref={form}>
      <h2>{product.id ? "edit product" : "new product"}</h2>
      <div className="fields">
        {input("name", "name", { required: true })}
        {input("brand", "brand")}
        {input("barcode", "barcode", { inputMode: "numeric" })}
      </div>
      <div className="row">
        <button type="button" disabled={!!busy || !(term || p.barcode)} onClick={searchDatabase}>check ingredient database</button>
        <button type="button" disabled={!!busy || !(term || p.barcode)} onClick={searchAI}>✨ AI lookup</button>
      </div>
      {busy && <p className="muted">{busy}</p>}
      {message && <p>{message}</p>}
      {matches?.map((m, i) => (
        <button type="button" className="match" key={i} onClick={() => { fill(m); setMatches(null); }}>
          use: {m.brand} {m.name} {m.ingredients ? "(has ingredients)" : "(no ingredients listed)"}
        </button>
      ))}
      {matches?.length > 0 && <p className="muted">Data from Open Beauty Facts (ODbL).</p>}
      {sources.map((u) => <p key={u}><a href={u} target="_blank" rel="noreferrer">{u}</a></p>)}
      <div className="fields">
        <label>type
          <select value={p.type} onChange={(e) => setP({ ...p, type: e.target.value, subtype: "" })}>
            {Object.keys(TYPES).map((t) => <option key={t}>{t}</option>)}
          </select>
        </label>
        <label>category
          <select value={p.subtype} onChange={set("subtype")}>
            <option value="">(choose one)</option>
            <SubtypeOptions type={p.type} />
          </select>
        </label>
        <label>list
          <select value={p.status} onChange={set("status")}>
            <option value="have">have it</option>
            <option value="want">want it</option>
          </select>
        </label>
        <label>overall rating
          <select value={p.rating} onChange={set("rating")}>
            {[0, 1, 2, 3, 4, 5].map((n) => <option key={n} value={n}>{n ? "★".repeat(n) : "not rated"}</option>)}
          </select>
        </label>
        {input("color", "color / shade")}
        {input("scent", "scent")}
        {input("claimedHours", "claimed wear (hours)", { type: "number", min: 0, step: 0.5 })}
        {(TYPES[p.type]?.fields ?? []).map((f) => (
          <label key={f}>{f}
            <input value={p.details[f] || ""}
              onChange={(e) => setP({ ...p, details: { ...p.details, [f]: e.target.value } })} />
          </label>
        ))}
      </div>
      {input("url", "link to product", { type: "url", placeholder: "https://..." })}
      <label>ingredients<textarea rows="3" value={p.ingredients} onChange={set("ingredients")} /></label>
      <label>notes<textarea rows="2" value={p.notes} onChange={set("notes")} /></label>
      <p className="muted">
        Look up single ingredients in the EU's{" "}
        <a href="https://ec.europa.eu/growth/tools-databases/cosing/" target="_blank" rel="noreferrer">CosIng database</a>.
      </p>
      <div className="row">
        <button className="primary">save</button>
        <button type="button" onClick={close}>cancel</button>
      </div>
    </form>
  );
}
