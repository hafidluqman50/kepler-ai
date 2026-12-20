import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

/** Rough token count (about four characters per token), mirrors the backend estimate. */
export function estimateTokens(text: string) {
  const n = [...text].length;
  return n === 0 ? 0 : Math.floor(n / 4) + 1;
}

export function initials(name: string) {
  return (name.trim()[0] ?? "?").toUpperCase();
}

/** Replaces Tavern-style {{char}} / {{user}} placeholders for display, the same way the backend does in the prompt. */
export function fillNames(text: string, char: string, user: string) {
  return text.replace(/\{\{char\}\}/gi, char).replace(/\{\{user\}\}/gi, user);
}
