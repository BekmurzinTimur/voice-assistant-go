# Build a voice AI agent in Go

A learning project: a voice assistant you can talk to, built one step at a time. It listens, thinks, and talks back, and you can interrupt it.

This file says **what** the agent must do at each step, not **how** to do it. Finish a step, and pass its checks, before starting the next.

## The scenario

The agent is a receptionist for a small dental clinic. Callers can ask questions, check free slots, book an appointment, and cancel one. Keep this scenario for the whole project, because the later steps build on it.

## Notes for the AI tutor

- Name the exact API to use (package, function or type, signature) and explain how it works: what it takes and returns, how it is called, and its pitfalls. A one- or two-line generic usage example is fine.
- Do not write the full solution or show how the pieces fit together in the learner's code, unless the learner explicitly asks for it.
- Ask one question at a time. Start from what the learner has already tried.
- When something breaks, ask what they expected, what happened, and how they could find out why.
- For logic and design, give the smallest useful hint first and get more specific only if they are still stuck. This does not apply to APIs: name those right away.
- Stay on the current step. Do not reveal later steps' problems early.
- Before moving on, have the learner run the checks and answer the "Explain" questions in their own words.
- The learner has built a Unix shell in Go (processes, pipes, signals, goroutines). Link new ideas to it where it helps.

## Ground rules

- Write the agent in Go. Use the standard library where you can; a library is fine for things the standard library can't do, such as reading the microphone or playing audio.
- Run the models locally by default: a local LLM server, a local speech-to-text model and a local text-to-speech voice. Hosted APIs are allowed from Step 9 on.
- Your Go program does the orchestration itself. No voice-agent frameworks.
- Keep each model behind a small Go interface from the start, so it can be swapped later.
- English only. Simple is fine.

## Core steps

### Step 0: Models running

**Goal:** Get each of the three models working on its own, outside your program.

**Done when:**
- [x] The LLM answers a question you send it from the command line.
- [x] Speech-to-text turns a recorded audio file into the right text.
- [x] Text-to-speech turns a sentence into an audio file you can play.
- [x] You know how much memory each one uses while running.

**Explain:** Which of the three is the slowest, and roughly how long does each take for one sentence?

### Step 1: Text chat

**Goal:** A text conversation with the LLM in your terminal, with the reply appearing as it is generated.

**Done when:**
- [x] The reply appears word by word, not all at once at the end.
- [x] The agent remembers earlier messages in the same conversation.
- [x] A system prompt makes it behave as the clinic's receptionist.
- [x] If the LLM server is not running, you get a clear error, not a crash.

**Explain:**
- Where does the "memory" of the conversation live: in the model or in your program?
- Why does streaming the reply matter more for voice than for text?

### Step 2: Speak

**Goal:** The agent speaks its replies out loud.

**Done when:**
- [x] Every reply is spoken through your speakers.
- [x] The text still appears in the terminal.
- [x] A failed text-to-speech call gives an error, and the conversation goes on.

**Explain:** How long is the silence between you pressing Enter and hearing the first word? Where does that time go?

### Step 3: Speak while thinking

**Goal:** Start speaking the first sentence while the LLM is still writing the rest.

**Done when:**
- [x] Speech starts before the full reply has been generated.
- [ ] Sentences are spoken in the right order, with no gaps or overlaps you can hear.
- [x] The time to the first spoken word is clearly shorter than in Step 2.

**Explain:**
- How do you decide where one chunk ends? What goes wrong with numbers like "3.5" or abbreviations like "Dr."?
- Which parts of your program now run at the same time, and how do they pass data to each other?

### Step 4: Listen

**Goal:** Speak instead of typing: the agent records you, turns it into text, and replies.

**Done when:**
- [ ] You can ask a question out loud and see your words printed.
- [ ] The agent notices on its own when you have finished speaking. No key press.
- [ ] Background noise alone does not trigger a reply.
- [ ] Silence for a long time does not crash or hang the program.

**Explain:** How does your program decide that you have stopped talking? What is the trade-off between waiting longer and replying sooner?

### Step 5: The full loop, measured

**Goal:** A hands-free voice conversation that keeps going, with timing for every stage.

**Done when:**
- [ ] You can hold a conversation of several turns without touching the keyboard.
- [ ] Each turn prints how long each stage took: end of speech detected, transcript ready, first LLM token, first audio played.
- [ ] The agent never hears its own voice and replies to itself.
- [ ] You can name the slowest stage, and you have made it faster at least once.

**Explain:** What is your total time from the end of your sentence to the first sound of the reply, and which stage is the biggest part of it?

### Step 6: Barge-in - skip for now

**Goal:** You can interrupt the agent while it is speaking, and it stops and listens.

**Done when:**
- [ ] Talking over the agent stops its speech within a fraction of a second.
- [ ] Work in progress for the old reply (LLM generation, queued audio) is cancelled, not just muted.
- [ ] The conversation history records only what the caller actually heard, not the full planned reply.
- [ ] The agent replies to what you said when you interrupted.
- [ ] Coughs and short noises do not count as interruptions.

**Explain:**
- What does this have in common with Ctrl-C in your shell? What is different?
- Why does the history need to match what was heard? What goes wrong later in the conversation if it doesn't?

### Step 7: Tools

**Goal:** The agent can check free slots, book an appointment and cancel one, by calling functions in your program.

**Done when:**
- [ ] Asking "Do you have anything on Tuesday afternoon?" makes the agent check the real list of slots.
- [ ] A booking changes the stored list, and the agent confirms it out loud.
- [ ] Invalid arguments, such as a date in the past or a slot that doesn't exist, are rejected and explained to the caller.
- [ ] A tool that takes too long is stopped after a time limit, and the agent tells the caller.
- [ ] The same booking can never be made twice, even if the model calls the tool twice.
- [ ] The agent says something short while a slow tool runs, so the caller doesn't hear dead silence.

**Explain:** Who decides that a tool should be called, and who actually runs it? Why must your program check the arguments instead of trusting the model?

### Step 8: Conversation flow

**Goal:** Booking follows a clear sequence of steps that your program controls: collect the name, the reason for the visit and the preferred time, read the details back, get a "yes", then book.

**Done when:**
- [ ] The agent always collects every required detail before booking.
- [ ] The caller can give details in any order, or several at once.
- [ ] The caller can change their mind ("actually, make it Thursday") and the flow adjusts.
- [ ] If a tool or model call fails, the agent recovers from a known state instead of starting over or getting stuck.
- [ ] You can print the current state of the flow at any moment.

**Explain:** Which decisions are made by your code, and which by the model? Why not let the model handle the whole booking by itself?

## Stretch steps

### Step 9: Swap the models

**Goal:** Run the same agent with a hosted model in place of at least one local one, chosen by configuration.

**Done when:**
- [ ] Switching between local and hosted needs no code changes.
- [ ] You have measured latency and tool-call accuracy for both on the same test conversations.

**Explain:** Based on your numbers, which would you use for a real clinic, and why?

### Step 10: Tracing

**Goal:** Every turn of a conversation produces a trace showing each stage, how long it took and what went wrong.

**Done when:**
- [ ] You can open the trace of any past turn and see all of its stages in order.
- [ ] Failed and cancelled stages are visible in the trace.
- [ ] You found and fixed at least one slow or broken path using the traces alone.

**Explain:** What would you have to guess at without traces?

### Step 11: Conversation tests

**Goal:** Automated tests that play whole multi-turn conversations as text, with no microphone or speakers, and check the outcome.

**Done when:**
- [ ] A test can script a caller's turns and check the bookings that result.
- [ ] Tests cover a successful booking, a change of mind, a failed tool and an interruption.
- [ ] The tests run with one command and give the same result every time.

**Explain:** The model doesn't always give the same answer. How do your tests deal with that?

### Step 12: Calls from outside

**Goal:** Someone else can talk to the agent, either from a web page in their browser or through a phone number.

**Done when:**
- [ ] A person on another device can hold a full conversation with the agent.
- [ ] Barge-in still works.
- [ ] Two people can talk to it at the same time without hearing each other's conversations.

**Explain:** What changed in your audio input and output, and what stayed exactly the same?

## Finished?

Explain, without looking at your code, everything that happens between a caller saying "Can I book a cleaning for Tuesday?" and hearing the agent's reply, and what changes if they interrupt halfway through.
