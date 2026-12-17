// SPDX-License-Identifier: GPL-3.0-or-later

import { execFile } from "node:child_process"
import { promisify } from "node:util"
import { Plugin } from "@opencode/plugin"

const execFileAsync = promisify(execFile)

export default Plugin.define({
  id: "bui-go-lint",
  async setup(ctx) {
    const pending = new Set<string>()

    await ctx.tool.hook("execute.after", ({ sessionID, tool, status, input }) => {
      if (status !== "completed" || !["patch", "apply_patch", "edit", "write"].includes(tool)) return

      const args = input as { patchText?: string; patch?: string; path?: string; filePath?: string }
      const patch = typeof input === "string" ? input : args.patchText ?? args.patch
      const changed = patch
        ? /^\*\*\* (?:Add File|Update File|Delete File|Move to): .+\.go$/m.test(patch)
        : (args.path ?? args.filePath)?.endsWith(".go")
      if (changed) pending.add(sessionID)
    })

    await ctx.session.hook("experimental.idle", async ({ sessionID, background }) => {
      if (background.some((work) => work.sessionID === sessionID)) return
      if (!pending.delete(sessionID)) return

      try {
        await execFileAsync("golangci-lint", ["run", "./..."], {
          cwd: ctx.location.directory,
          timeout: 120_000,
        })
      } catch (error) {
        const output = error instanceof Error ? error.message : String(error)
        const result = error as { stdout?: string; stderr?: string }
        await ctx.session.synthetic({
          sessionID,
          text: `golangci-lint failed. Fix the findings and rerun it.\n\n${result.stdout ?? ""}${result.stderr ?? ""}${output}`,
        })
      }
    })
  },
})
