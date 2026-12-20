// Script themes: the names the backend accepts (service/script.Themes) and
// the swatch colour each one shows. Order matches the editor's swatch row.
export const scriptThemes = [
  { id: "purple", label: "Ungu", from: "#9b6bff", to: "#6d3fe0" },
  { id: "indigo", label: "Indigo", from: "#6c74ff", to: "#3b3fb8" },
  { id: "sky", label: "Langit", from: "#7cc9ff", to: "#3a9df0" },
  { id: "teal", label: "Teal", from: "#2ec4c4", to: "#13807f" },
  { id: "green", label: "Hijau", from: "#3fcf62", to: "#1f8a3a" },
  { id: "emerald", label: "Zamrud", from: "#4ee59a", to: "#1fa866" },
  { id: "jade", label: "Giok", from: "#2fbf8a", to: "#137a59" },
  { id: "orange", label: "Oranye", from: "#f08a3c", to: "#c25412" },
  { id: "amber", label: "Kuning", from: "#ffc24d", to: "#e88a12" },
  { id: "red", label: "Merah", from: "#f0565a", to: "#b5262b" },
  { id: "pink", label: "Pink", from: "#ff5c9a", to: "#e0245e" },
] as const;

export function themeOf(id: string) {
  return scriptThemes.find((t) => t.id === id) ?? scriptThemes[0];
}

export function themeGradient(id: string) {
  const t = themeOf(id);
  return `linear-gradient(135deg, ${t.from}, ${t.to})`;
}

export const scriptStarter = `// context.chat.last_message   pesan terbaru (teks)
// context.chat.last_messages  pesan terakhir sesuai message depth: [{ role: "user" | "char", text }]
// context.character.personality / .scenario  bisa diubah
// context.world_info.push("...")  tambah world info untuk balasan ini
// console.log(...)  muncul di uji coba dan prompt preview

const msg = context.chat.last_message.toLowerCase();

if (msg.includes("hujan")) {
  context.character.scenario += " Hujan turun makin deras di luar jendela.";
}
`;
