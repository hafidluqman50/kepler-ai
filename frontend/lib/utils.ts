const estimateTokens = (text: string) => {
    const length = [...text].length;
    return length === 0 ? 0 : Math.floor(length / 4) + 1;
};

const initials = (name: string) => {
    return (name.trim()[0] ?? '?').toUpperCase();
};

const fillNames = (text: string, char: string, user: string) => {
    return text.replace(/\{\{\s*char\s*\}\}|\{\s*char\s*\}/gi, char).replace(/\{\{\s*user\s*\}\}|\{\s*user\s*\}/gi, user);
};

const isFork = (title: string) => /^Fork at message \d+$/.test(title);

export { estimateTokens, initials, fillNames, isFork };
