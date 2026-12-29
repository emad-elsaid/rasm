# Rasm Reel

Run the [video demos](https://x.com/stringnickq/status/2137672304125501556) from the repository root:

```sh
go run ./cmd/reel
```

Use the top tabs to switch scenes, or start with `-scene shaders`.

| Scene | Try it |
| --- | --- |
| Log | Scroll a million rows, jump to the middle or end, and select a row. The header shows how many rows are mounted. |
| Cells / Cards | Pause 600 changing cells or 150 moving cards. **Frame cost** measures up to 120 recent calls to Rasm’s `Context.Render` in milliseconds, excluding display wait. |
| Counter | Click **Add**, edit the JSON and click **Apply**. **Try coral** changes the style without resetting the count. |
| Motion | Click the board to replay the springs, or select a swatch to expand it. |
| Shaders | Move the pointer, adjust the sliders, or click a glass tile. **Show code** opens the GLSL source. A simplified software preview runs when GLSL is unavailable. |
| Studio | Change the design kit across Dashboard, Inbox, Player, Shop and Phone. Click products to add them and the basket to clear it. Player and Phone share a silent playback simulation. |

To reload the counter style on save, create `style.json` with `{"scale":7,"color":"#ff916c","bold":true}` and run:

```sh
go run ./cmd/reel -scene counter -style style.json
```

Use `-dump frame.png` for one headless frame or `-timeout 5s` to close the window automatically.
