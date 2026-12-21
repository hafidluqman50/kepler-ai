// Script themes: the names the backend accepts (service/script.Themes) and
// the swatch colour each one shows. Order matches the editor's swatch row.
export const scriptThemes = [
  { id: "purple", label: "Purple", from: "#9b6bff", to: "#6d3fe0" },
  { id: "indigo", label: "Indigo", from: "#6c74ff", to: "#3b3fb8" },
  { id: "sky", label: "Sky", from: "#7cc9ff", to: "#3a9df0" },
  { id: "teal", label: "Teal", from: "#2ec4c4", to: "#13807f" },
  { id: "green", label: "Green", from: "#3fcf62", to: "#1f8a3a" },
  { id: "emerald", label: "Emerald", from: "#4ee59a", to: "#1fa866" },
  { id: "jade", label: "Jade", from: "#2fbf8a", to: "#137a59" },
  { id: "orange", label: "Orange", from: "#f08a3c", to: "#c25412" },
  { id: "amber", label: "Amber", from: "#ffc24d", to: "#e88a12" },
  { id: "red", label: "Red", from: "#f0565a", to: "#b5262b" },
  { id: "pink", label: "Pink", from: "#ff5c9a", to: "#e0245e" },
] as const;

export function themeOf(id: string) {
  return scriptThemes.find((t) => t.id === id) ?? scriptThemes[0];
}

export function themeGradient(id: string) {
  const t = themeOf(id);
  return `linear-gradient(135deg, ${t.from}, ${t.to})`;
}

export const scriptStarter = `// context.chat.last_message   the newest message (text)
// context.chat.last_messages  the latest messages, up to message depth: [{ role: "user" | "char", text }]
// context.character.personality / .scenario  can be changed
// context.world_info.push("...")  adds world info for this reply
// console.log(...)  shows in Try it and the prompt preview

const msg = context.chat.last_message.toLowerCase();

if (msg.includes("rain")) {
  context.character.scenario += " The rain grows heavier outside the window.";
}
`;
