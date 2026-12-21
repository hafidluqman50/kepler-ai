const TypingDots = ({ label = 'Waiting for a reply' }: { label?: string }) => {
    return (
        <span role="status" aria-label={label} className="inline-flex h-9 w-fit items-center gap-1.5 rounded-full bg-surface px-4">
            <span className="typing-dot" />
            <span className="typing-dot" />
            <span className="typing-dot" />
        </span>
    );
};

export { TypingDots };
