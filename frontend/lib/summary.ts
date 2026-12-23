// Owns: the last failed automatic summary of a chat, and when to try again.
// Does not own: making the summary (ChatRoom, the API).
// Tier: client (localStorage), per chat.

type SummaryFailure = { messageCount: number; error: string };

const retryAfterMessages = 10;

const keyOf = (chatId: string) => `kepler:summary-failure:${chatId}`;

function readSummaryFailure(chatId: string): SummaryFailure | null {
    try {
        return JSON.parse(window.localStorage.getItem(keyOf(chatId)) ?? 'null');
    } catch {
        return null;
    }
}

function writeSummaryFailure(chatId: string, failure: SummaryFailure | null) {
    try {
        if (failure) window.localStorage.setItem(keyOf(chatId), JSON.stringify(failure));
        else window.localStorage.removeItem(keyOf(chatId));
    } catch {
        return;
    }
}

function summaryPaused(chatId: string, messageCount: number) {
    const failure = readSummaryFailure(chatId);
    return failure !== null && messageCount < failure.messageCount + retryAfterMessages;
}

export { readSummaryFailure, summaryPaused, writeSummaryFailure };
