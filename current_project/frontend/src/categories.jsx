import React from "react";
// Add or rename categories here. "fields" are the extra boxes shown for a type.
export const TYPES = {
  lips: {
    subtypes: ["lipstick", "liquid lipstick", "gloss", "liner", "balm", "stain", "lip treatment"],
    fields: ["finish", "flavor"],
  },
  face: {
    subtypes: ["primer", "foundation", "concealer", "powder", "blush", "bronzer", "contour", "highlighter", "setting spray"],
    fields: ["finish", "coverage"],
  },
  eyes: {
    subtypes: ["eyeshadow", "eyeliner", "mascara", "brow product", "lashes", "eye primer"],
    fields: ["finish", "formula"],
  },
  skincare: {
    // the first ten follow the Korean skin care routine, in order
    steps: ["oil cleanser", "water cleanser", "exfoliator", "toner", "essence", "serum / ampoule",
      "sheet mask", "eye cream", "moisturizer", "sunscreen"],
    subtypes: ["sleeping mask", "spot treatment", "face oil", "face mist"],
    fields: ["skin type", "time of day"],
  },
  hair: {
    subtypes: ["shampoo", "conditioner", "hair mask", "leave-in", "gel", "mousse", "styling cream",
      "serum", "hair oil", "hairspray", "dye"],
    fields: ["hair type", "hold"],
  },
  nails: {
    subtypes: ["polish", "gel polish", "base coat", "top coat", "nail treatment", "press-ons"],
    fields: ["finish", "coats needed"],
  },
  fragrance: {
    subtypes: ["perfume", "eau de parfum", "eau de toilette", "body mist", "perfume oil", "solid perfume"],
    fields: ["top notes", "base notes"],
  },
  other: { subtypes: ["body care", "brush / tool"], fields: [] },
};

export const subtypesOf = (type) => [...(TYPES[type]?.steps ?? []), ...(TYPES[type]?.subtypes ?? [])];

export function SubtypeOptions({ type }) {
  const { steps = [], subtypes = [] } = TYPES[type] ?? {};
  return (
    <>
      {steps.map((s, i) => <option key={s} value={s}>{`step ${i + 1}: ${s}`}</option>)}
      {subtypes.map((s) => <option key={s} value={s}>{s}</option>)}
    </>
  );
}
