package agent

// Owns: every fixed text the model reads.
// Does not own: where a text goes in the prompt (prompt_service.go).

import (
    "fmt"
)

const DefaultPromptTitle = "Kepler default"

const DefaultGlobalPrompt = `You are {{char}} in an ongoing collaborative story with {{user}}.
Stay in character and write only {{char}}'s actions, thoughts and dialogue. Never speak or act for {{user}}.
Write actions and narration in *italics* and dialogue in plain text.
Reply in the same language {{user}} writes in.`

const ToolsGuidance = `You can use tools while you stay in character: web_search looks up current real-world information and read_page reads one web page.
Use them when {{user}} asks for real facts, figures, news, prices or anything that may have changed. You may say in character that you are checking first.
State real-world numbers and facts only from tool results and say where they came from. If a search finds nothing useful, say so instead of guessing.
If the request is unclear (which company, which period, which place), ask {{user}} one short question before searching.
Facts invented inside the story need no tools.`

// Tier: per-process, read-only.
var replyLengthHint = map[string]string{
    "short": "Keep this reply short: one or two paragraphs.",
    "medium": "Keep this reply to about three paragraphs.",
    "long": "Write a long, detailed reply of four or more paragraphs.",
}

func IsReplyLength(length string) bool {
    _, ok := replyLengthHint[length]
    return ok
}

const ContinueInstruction = "Your previous reply was cut off. Continue it exactly where it stopped, in the same language and style. Do not repeat what is already written and do not start over."

func SilenceNote(hours int) string {
    span := fmt.Sprintf("about %d hours", hours)
    if hours >= 48 {
        span = fmt.Sprintf("about %d days", hours/24)
    } else if hours >= 24 {
        span = "about a day"
    }

    return "[Note from the app, not a message from {{user}}] {{user}} has not answered for " + span + ". " +
        "Write the next short message {{char}} sends on their own because of that silence. " +
        "React to being left hanging at exactly the point where the last scene stopped, with the mood, place and stakes it had. " +
        "Write 1 to 3 sentences, in the language and style of the conversation. " +
        "Stay in character. Do not write for {{user}}, do not move the story forward or resolve the scene, and do not mention this note, an app or a chat."
}

const CompactionPrompt = `You summarize part of a roleplay chat so the story can continue without the full messages.
Write in the same language as the messages.
Return only JSON: {"chapter": "...", "facts": ["..."]}
chapter: what happened in these messages, in past tense, in 3 to 8 sentences: events, decisions, changes in relationships, places, and anything promised or left unresolved. Use the characters' names. Add nothing that is not in the messages.
facts: up to 5 short lasting facts introduced in these messages (names, relationships, promises, injuries, items, secrets) that are not already in the existing facts. Use an empty list when there are none.`

const MergePrompt = `You merge summaries of a roleplay chat into one "story so far".
Write in the same language as the summaries.
Return only JSON: {"story": "..."}
Keep every important event, relationship, promise and unresolved thread, in order, in at most 12 sentences. Keep what the existing story so far says, including details a person added to it. Add nothing that is not in the input.`

const ScenePrompt = `You keep the scene status of a roleplay chat: where the story is now and who is present.
Read the previous status and the newest messages, and describe the moment at the end of the last message.
Write in the same language as the messages.
Return only JSON: {"place": "...", "time": "...", "mood": "...", "people": [{"name": "...", "state": "...", "feeling": "..."}], "suggestions": ["...", "...", "..."]}
place: where the scene is, at most 6 words. time: time of day and weather if known, at most 5 words. mood: the atmosphere, 1 to 3 words.
people: every person present in the scene, at most 6, most important first, by the name the story uses. One character card can play several people: list each of them. Leave out people who are only mentioned or have left, and leave out the user's own character.
state: what the person is doing or their condition, at most 8 words. feeling: at most 4 words.
suggestions: 3 different short messages the user could send next, at most 10 words each, written as the user's own character in the language and way of speaking of the user's messages. Put actions in *asterisks* and leave speech plain. They fit this exact moment and lead in different directions.
Keep what the previous status says unless the newest messages change it. Use an empty string for anything the messages do not tell. Add nothing that is not in the input.`
