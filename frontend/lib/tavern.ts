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
const toText = (value: unknown) => (typeof value === 'string' ? value : '');
const list = (value: unknown) => (Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string') : []);

const textChunks = (buffer: ArrayBuffer): Record<string, string> => {
    const bytes = new Uint8Array(buffer);
    const sig = [137, 80, 78, 71, 13, 10, 26, 10];
    if (!sig.every((right, index) => bytes[index] === right)) return {};
    const view = new DataView(buffer);
    const latin1 = new TextDecoder('latin1');
    const output: Record<string, string> = {};
    let offset = 8;
    while (offset + 8 <= bytes.length) {
        const chunkLength = view.getUint32(offset);
        const type = latin1.decode(bytes.subarray(offset + 4, offset + 8));
        const payload = bytes.subarray(offset + 8, offset + 8 + chunkLength);
        if (type === 'tEXt') {
            const nul = payload.indexOf(0);
            if (nul > 0) output[latin1.decode(payload.subarray(0, nul))] = latin1.decode(payload.subarray(nul + 1));
        }

        if (type === 'IEND') break;
        offset += 12 + chunkLength;
    }

    return output;
};

const decodeBase64Utf8 = (base64: string) => {
    const bin = atob(base64.trim());
    const bytes = Uint8Array.from(bin, (character) => character.charCodeAt(0));
    return new TextDecoder('utf-8').decode(bytes);
};

const readTavernCard = async (file: File): Promise<TavernCard | null> => {
    const chunks = textChunks(await file.arrayBuffer());
    const encoded = chunks.ccv3 ?? chunks.chara;
    if (!encoded) return null;
    let json: Raw;
    try {
        json = JSON.parse(decodeBase64Utf8(encoded));
    } catch {
        return null;
    }

    const raw = (json.data && typeof json.data === 'object' ? json.data : json) as Raw;
    const book = (raw.character_book && typeof raw.character_book === 'object' ? raw.character_book : {}) as Raw;
    const entries = Array.isArray(book.entries) ? (book.entries as Raw[]) : [];

    const personality = [toText(raw.description), toText(raw.personality) && `Personality: ${toText(raw.personality)}`].filter(Boolean).join('\n\n');

    return {
        name: toText(raw.name),
        personality,
        scenario: toText(raw.scenario),
        greetings: [toText(raw.first_mes), ...list(raw.alternate_greetings)].filter((greeting) => greeting.trim()),
        example: toText(raw.mes_example),
        tags: list(raw.tags),
        notes: toText(raw.creator_notes),
        lore: entries
            .filter((rawItem) => toText(rawItem.content).trim())
            .map((rawItem, index) => ({
                title: toText(rawItem.name) || toText(rawItem.comment) || `Entry ${index + 1}`,
                keys: list(rawItem.keys),
                content: toText(rawItem.content),
                always_active: rawItem.constant === true,
            })),
    };
};

export { readTavernCard };
