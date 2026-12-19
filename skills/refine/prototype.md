# Prototype

A prototype is **throwaway code that answers one question**. The question decides the shape: "does this logic or state model feel right?" is a logic prototype, "what should this look like?" is a UI prototype. If it is ambiguous and the user isn't reachable, follow the surrounding code (a backend module → logic, a page → UI) and state the assumption at the top.

## Rules for both

1. **Throwaway and marked as such.** Put it next to the code it is for, named so a reader sees it is a prototype. Follow the project's routing convention; invent no new top-level structure.
2. **Trivial to run**: one command in the project's task runner, or one HTML file to double-click.
3. **No persistence, no polish.** State lives in memory unless persistence is the question. No tests, no abstractions, no generalising, no real mutations (point them at a stub).
4. **Surface the state** after every action or variant switch.
5. **Capture it when done.** Fold the validated decision into the real code, rewritten properly. Commit the prototype to a throwaway branch, out of main, with a pointer from the issue, and record the verdict and the question it settled.

## Logic

Write the question in a visible intro. Put the logic in one pure module (a reducer, a state machine, pure functions or a small class, whichever fits the question) with no DOM access, so it lifts into the codebase unchanged. Around it, one self-contained HTML file, no framework or server, written for a non-developer in domain language: the current state as a readable panel re-rendered after each click, one button per action, and tabbed walkthroughs (happy path, a tricky edge, something that should be illegal) that reset to a known state. Restrained styling, no animations.

## UI

Default to 3 structurally different variants, at most 5: different layout, hierarchy and primary affordance, not colours. Render them on the existing page behind `?variant=`, keeping its data fetching; use a new throwaway route only when no page could host it. Add a floating bottom bar (previous, current label, next; `←`/`→` keys except in inputs) that updates the URL and is hidden in production builds. Share little between variants. When one wins, fold it in and drop the others and the bar from main.
