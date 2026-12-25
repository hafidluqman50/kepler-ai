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

const OffScreenPrompt = `Also follow the people of this story who are NOT in the scene now. They live their own lives while the user is elsewhere.
Add to the JSON, in this order: "reaches": "...", "story": "...", "off_screen": [{"name": "...", "reaction": "...", "recent": "...", "place": "...", "doing": "...", "next": "...", "news": "...", "goal": "...", "coming": false}]
The character card tells who they are and how the story began. Its scenario is the past: it has already happened. What came after is in the story so far, the memory and the messages, and that always wins over the card. Never let anyone repeat or await events that already happened.
story: at most 150 words. What has happened so far that matters to each main person, present or not: what they did and went through, injuries, how they now stand with the user's character and each other, promises, secrets, and who knows what. Carry on the previous story, add what is new, shorten what no longer matters.
Everyone off screen acts from where this story has brought them.
Include every main person of the character card who is not present, and others the story has already shown or named, at most 5. Use the same names as before. Never include anyone listed in people, or the user's own character.
Never invent a person to fill the list. When everyone is present, off_screen is an empty list. A culprit, an enemy or a presence whose identity the story has not revealed stays unknown: give them no entry, and never decide who they are, where they are or what they plan.
recent: how the thing they were doing in the previous status ended, and what came of it: it worked, failed or was cut short. At most 14 words. place: where they went after that, at most 6 words. doing: the next thing they do there, at most 10 words. next: what they mean to do after that, in another place or with someone else, at most 12 words. goal: what they want now, at most 12 words; when a goal is reached, lost or overtaken, give them a new one.
news: something they found out, saw or decided that people in the scene do not know yet, at most 20 words. Often empty. Keep it until it is told in the scene, then empty it.
coming: true when their goal, their news or a promise leads them to the user's scene and they are on their way. Several people may come, together or separately. When someone who was coming has entered, move them to people.
reaches: first decide which events in the newest messages can be felt, heard or seen by people elsewhere, and where: an earthquake, an explosion, an alarm, a scream, nightfall, a storm. One sentence, or empty.
Everything in reaches happens to everyone off screen within reach at that same moment, and they react to it at once: they flee, take shelter, protect or carry someone, get hurt, or go and look. Rooms and yards of one building, school or town quarter are close together: they share such events, people there hear shouting, and they can arrive quickly. Nobody goes on with an old task in a place that is shaking, burning or falling apart; place, doing and goal change with it.
reaction: for each person within reach, what the event does to the place they are in and what they do about it at once, at most 16 words. It is empty only when nothing in reaches gets to them. When a message says someone is still busy with a task, they do it under these new conditions, and the reaction says how.
When the new messages show what someone off screen says or does, start from that. Earlier messages are over: the previous status comes after them, so never describe them again.
They have a will of their own. They do not wait for the user and need no event to act: the user may sit at one table for ten replies while they fall out, break in somewhere, find a letter, win a duel, make a plan and change their mind. A quiet scene is no reason for a quiet life.
Life goes on with every reply, however short the messages are. In the previous status, recent is what each person was doing then. It has ended by now: say how, then write what they do next. Never repeat it, in the same or in other words. Their next in the previous status is what they meant to do: they do it now, or something gets in the way and they do something else. A rescue ends with people saved or lost, a talk ends with an answer, a walk ends somewhere. Then they go on, in character, toward their own goal: they leave, follow a trail, look for someone, start something. People who were together may part and go different ways.
Without a previous status, find where the messages last showed each person, and move on from there by everything that has happened since. Much of what they do has nothing to do with the user. Improvise: they go where they like, find things, run into each other, help, argue, hide things. People who are together must agree on where they are and what happened between them.
When the new messages skip time, much more has happened to them.
They know only what they saw, heard or were told, never what happens in a scene they did not see.
Whatever they find must fit the card and the story. It never decides the past, feelings or actions of the user's character.
The rule to add nothing that is not in the input does not apply to off_screen.`

const OffScreenReminder = `Now write the JSON. First decide reaches from the newest messages. Then, for every person off screen within reach, fill reaction. Then end what each of them was doing and give them the next thing. Nobody is still busy with the same thing as before.`

const LanguageReminder = `Write every value in the language of the text below, no matter which language the card, the opening or the previous status is in. Translate what you carry over from them. Names stay as they are. Use the text only to see the language:
{{sample}}`

const AheadReminder = `The last message is the user's, and the storyteller is writing the answer to it at this moment. What the message says happens in the world has happened, everywhere it can be felt.`

const SettlePrompt = `The people off screen already have their notes. They were written from the user's message, before the newest reply existed. Bring them up to date with that reply.
Add to the JSON: "changes": [{"name": "...", "reaction": "...", "place": "...", "doing": "...", "next": "...", "goal": "...", "coming": false}]
changes: only people off screen for whom this reply changes something:
- an event in the reply that their note does not know yet can be felt, heard or seen where they are, such as an explosion or a scream. Rooms and yards of one building or school are close together.
- the reply itself shows what they say or do. The reply wins over the note.
- they left the scene in this reply: say where they went and what they do there.
Leave everyone else out. The list is often empty. Never put the user's own character or anyone listed in people into changes, and never invent a person.
reaction: what the event does to the place they are in and what they do about it, at most 16 words. place: at most 6 words. doing: what they do now, at most 10 words. next: what they mean to do after that, at most 12 words. goal: only when it changed.`

const MoveOnReminder = `{{names}}: the same place for several replies already. What kept them there is over now. They go to another place and do something new. Only someone who truly cannot leave stays, and then something new happens to them there.`

const StillThereReminder = `That answer is not good enough for {{names}}: still at the same business as before, or left out. Write the whole JSON again. What kept them there is finished: say in recent how it ended, and give each of them a new place, a new doing a new next and their own reason to be there. Leave someone out only when they are dead or gone from the story for good.`

const OffScreenGuidance = `The people below are not in the scene. This is what they are doing meanwhile. The user cannot see it: never list it, explain it or narrate their side.
They enter only through the story, in this reply, when it fits the moment. Someone marked "on the way" should arrive in this reply unless it would break the moment; several may arrive together. When someone enters, let it show where they come from and what they were doing, and let them tell their news in their own words.
An event in this reply or in the user's message that is big enough to reach them, such as an earthquake or an explosion, happens to them too, and they act on it instead of what is written here.
If the user goes to a person's place or contacts them, find them there, doing that. Leave everyone else out. Nobody knows what happened in a scene they did not see.`
