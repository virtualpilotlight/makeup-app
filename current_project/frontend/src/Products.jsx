import React, { useState } from "react";
import { api } from "./api.js";
import ProductForm from "./ProductForm.jsx";

export default function Products({ products, query, setQuery, run }) {
  const [editing, setEditing] = useState(null); // null, {} for new, or a product

  return (
    <>
      <div className="toolbar">
        <input type="search" placeholder="search name, brand, color, ingredient..."
          value={query} onChange={(e) => setQuery(e.target.value)} />
        <button className="primary" onClick={() => setEditing({})}>+ add product</button>
      </div>
      {editing && (
        <ProductForm key={editing.id ?? "new"} product={editing} run={run} close={() => setEditing(null)} />
      )}
      {products.length === 0 && <p className="muted">Nothing here yet.</p>}
      <div className="grid">
        {products.map((p) => <Card key={p.id} p={p} run={run} edit={() => setEditing(p)} />)}
      </div>
    </>
  );
}

function Card({ p, run, edit }) {
  const [hours, setHours] = useState("");

  async function logWear(e) {
    e.preventDefault();
    if (await run(() => api(`/products/${p.id}/wears`, { method: "POST", json: { hours: Number(hours) } }))) {
      setHours("");
    }
  }
  function upload(e) {
    const file = e.target.files[0];
    if (!file) return;
    const form = new FormData();
    form.append("photo", file);
    run(() => api(`/products/${p.id}/photos`, { method: "POST", form }));
    e.target.value = "";
  }

  const avg = Math.round(p.avgHours * 10) / 10;
  const extras = [
    ["color", p.color], ["scent", p.scent], ["barcode", p.barcode], ...Object.entries(p.details),
  ].filter(([, v]) => v);

  return (
    <article className="card">
      <div className="photos">
        {p.photoIds.map((id) => (
          <figure key={id}>
            <img src={`/api/photos/${id}`} alt={p.name} />
            <button aria-label="remove photo"
              onClick={() => confirm("Remove this photo?") && run(() => api(`/photos/${id}`, { method: "DELETE" }))}>×</button>
          </figure>
        ))}
      </div>
      <span className="tag">{p.type}</span> <span className="tag">{p.status} it</span>
      <h2>{p.name}</h2>
      <p className="muted">{p.brand}</p>
      <p className="stars" aria-label={`${p.rating} out of 5`}>{"★".repeat(p.rating)}{"☆".repeat(5 - p.rating)}</p>
      <dl>{extras.map(([k, v]) => <React.Fragment key={k}><dt>{k}</dt><dd>{v}</dd></React.Fragment>)}</dl>
      {p.notes && <p>{p.notes}</p>}
      {p.ingredients && <details><summary>ingredients</summary>{p.ingredients}</details>}
      <p>
        {p.wearCount > 0
          ? <>lasted <strong>{avg} h</strong> on average ({p.wearCount} wears)</>
          : "no wears logged"}
        {p.claimedHours > 0 && <>, claims {p.claimedHours} h</>}
        {p.wearCount > 0 && p.claimedHours > 0 && (
          <span className={avg >= p.claimedHours ? "good" : "bad"}>
            {avg >= p.claimedHours ? " ✓ lives up to it" : " ✗ falls short"}
          </span>
        )}
      </p>
      <form className="row" onSubmit={logWear}>
        <input type="number" min="0" step="0.5" required placeholder="hours it lasted today"
          value={hours} onChange={(e) => setHours(e.target.value)} />
        <button>log</button>
      </form>
      <div className="row">
        <label className="button">add photo
          <input type="file" accept="image/jpeg,image/png,image/webp,image/gif" onChange={upload} hidden />
        </label>
        <button onClick={edit}>edit</button>
        <button onClick={() => confirm(`Delete ${p.name}?`) && run(() => api(`/products/${p.id}`, { method: "DELETE" }))}>
          delete
        </button>
      </div>
    </article>
  );
}
