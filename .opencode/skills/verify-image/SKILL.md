---
name: Verify Image
description: Verify a rendered image (demo PNG, screenshot, golden frame) with a vision-capable subagent when the session's model cannot see images. Use after rendering any image artifact, before showing it to the user.
---

## When

The session model has no image input: `read` on an image returns "this
model does not support image input". Never hand the user an unverified
image artifact. Verify in the same session that produced the image.

## How

1. Build an expectation list first, from the code that rendered the
   image: every element, its approximate rectangle, its color. Never
   send the subagent to look without telling it what should be there.
2. Spawn a subagent:
   - agent: `general`
   - model: `opencode-go/hy4-flash` — verified to read images and the
     cheapest option. Fallback: `opencode-go/claude-haiku-5-5`.
   - prompt: the template below, with the path and expectations.
3. Cross-check the report against the expectation list yourself:
   - everything expected, nothing extra → the artifact is verified
   - element missing, misplaced, or wrong color → rendering bug:
     investigate numerically (sample pixels against analytic values)
     before touching code
   - subagent could not read the image → retry with the fallback model
4. Report the outcome to the user in one line; keep the subagent's full
   report out of the main thread unless something is wrong.

## Prompt template

    Read {path} with the read tool and verify it against this checklist.
    For each item state whether you see it, where it is, and its color.
    Then list anything present that the checklist does not mention.
    If the read tool errors, reply with the exact error text and stop.

    {expectations: one line per element — rectangle + color}

## Cost

One verification is an image (about 1-2k tokens) plus a short report:
a fraction of a cent on hy4-flash. Never skip it to save money.

## Verified models

Tested 2026-12-06 on `/tmp/opencode/rasm-demo.png` (440x330 Blender-style
panel). Both models read the image and reported every widget, positions
within a few pixels:

- `opencode-go/hy4-flash` — default ($0.07/M input)
- `opencode-go/claude-haiku-5-5` — fallback ($0.10/M input)

Retest both before changing the default: spawn each on the current demo
image and check the report covers the full checklist.
