// Reads a SillyTavern / TavernAI character card from a PNG. The card is JSON,
// base64-encoded in a tEXt chunk named "chara" (v1/v2) or "ccv3" (v3).

export type TavernCard = {
  name: string;
  personality: string;
  scenario: string;
  greetings: string[];
  example: string;
  tags: string[];
  notes: string;
  lore: { title: string; keys: string[]; content: string; always_active: boolean }[];
};

type Raw = Record<string, unknown>;
const str = (v: unknown) => (typeof v === "string" ? v : "");
const list = (v: unknown) => (Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : []);

function textChunks(buf: ArrayBuffer): Record<string, string> {
  const bytes = new Uint8Array(buf);
  const sig = [137, 80, 78, 71, 13, 10, 26, 10];
  if (!sig.every((b, i) => bytes[i] === b)) return {};
  const view = new DataView(buf);
  const latin1 = new TextDecoder("latin1");
  const out: Record<string, string> = {};
  let p = 8;
  while (p + 8 <= bytes.length) {
    const len = view.getUint32(p);
    const type = latin1.decode(bytes.subarray(p + 4, p + 8));
    const data = bytes.subarray(p + 8, p + 8 + len);
    if (type === "tEXt") {
      const nul = data.indexOf(0);
      if (nul > 0) out[latin1.decode(data.subarray(0, nul))] = latin1.decode(data.subarray(nul + 1));
    }
    if (type === "IEND") break;
    p += 12 + len;
  }
  return out;
}

function decodeBase64Utf8(b64: string) {
  const bin = atob(b64.trim());
  const bytes = Uint8Array.from(bin, (c) => c.charCodeAt(0));
  return new TextDecoder("utf-8").decode(bytes);
}

export async function readTavernCard(file: File): Promise<TavernCard | null> {
  const chunks = textChunks(await file.arrayBuffer());
  const encoded = chunks.ccv3 ?? chunks.chara;
  if (!encoded) return null;
  let json: Raw;
  try {
    json = JSON.parse(decodeBase64Utf8(encoded));
  } catch {
    return null;
  }
  // v2/v3 keep fields under data; v1 has them at the top level.
  const d = (json.data && typeof json.data === "object" ? json.data : json) as Raw;
  const book = (d.character_book && typeof d.character_book === "object" ? d.character_book : {}) as Raw;
  const entries = Array.isArray(book.entries) ? (book.entries as Raw[]) : [];

  // Tavern's "description" is the character definition; its "personality"
  // is a short summary. Both belong in Kepler's permanent personality field.
  const personality = [str(d.description), str(d.personality) && `Personality: ${str(d.personality)}`]
    .filter(Boolean)
    .join("\n\n");

  return {
    name: str(d.name),
    personality,
    scenario: str(d.scenario),
    greetings: [str(d.first_mes), ...list(d.alternate_greetings)].filter((g) => g.trim()),
    example: str(d.mes_example),
    tags: list(d.tags),
    notes: str(d.creator_notes),
    lore: entries
      .filter((e) => str(e.content).trim())
      .map((e, i) => ({
        title: str(e.name) || str(e.comment) || `Entry ${i + 1}`,
        keys: list(e.keys),
        content: str(e.content),
        always_active: e.constant === true,
      })),
  };
}
