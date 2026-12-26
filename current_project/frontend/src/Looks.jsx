import React, { useState } from "react";
import { api } from "./api.js";

export default function Looks({ looks, products, run }) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [picked, setPicked] = useState([]); // product ids in the order clicked
  const byId = new Map(products.map((p) => [p.id, p]));

  const toggle = (id) =>
    setPicked((old) => (old.includes(id) ? old.filter((x) => x !== id) : [...old, id]));

  async function save(e) {
    e.preventDefault();
    const ok = await run(() => api("/looks", { method: "POST", json: { name, description, productIds: picked } }));
    if (ok) {
      setName("");
      setDescription("");
      setPicked([]);
    }
  }

  return (
    <>
      <form className="card editor" onSubmit={save}>
        <h2>new look</h2>
        <div className="fields">
          <label>name<input required value={name} onChange={(e) => setName(e.target.value)} /></label>
          <label>description<input value={description} onChange={(e) => setDescription(e.target.value)} /></label>
        </div>
        <p className="muted">Click products in the order you apply them.</p>
        <div className="row">
          {products.map((p) => (
            <button type="button" key={p.id} className={picked.includes(p.id) ? "active" : ""} onClick={() => toggle(p.id)}>
              {picked.includes(p.id) && `${picked.indexOf(p.id) + 1}. `}{p.name}
            </button>
          ))}
        </div>
        <button className="primary">save look</button>
      </form>
      <div className="grid">
        {looks.map((l) => (
          <article className="card" key={l.id}>
            <h2>{l.name}</h2>
            <p className="muted">{l.description}</p>
            <ol>
              {l.productIds.map((id) => <li key={id}>{byId.get(id)?.name} <span className="muted">{byId.get(id)?.brand}</span></li>)}
            </ol>
            <button onClick={() => confirm(`Delete ${l.name}?`) && run(() => api(`/looks/${l.id}`, { method: "DELETE" }))}>delete</button>
          </article>
        ))}
      </div>
    </>
  );
}
