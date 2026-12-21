const estimateTokens = (text: string) => {
    const length = [...text].length;
    return length === 0 ? 0 : Math.floor(length / 4) + 1;
};

const initials = (name: string) => {
    return (name.trim()[0] ?? '?').toUpperCase();
};

const fillNames = (text: string, char: string, user: string) => {
    return text.replace(/\{\{char\}\}/gi, char).replace(/\{\{user\}\}/gi, user);
};

export { estimateTokens, initials, fillNames };
