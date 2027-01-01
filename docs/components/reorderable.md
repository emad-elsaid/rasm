# Reorderable

`reorderable.Reorderable` stacks ordinary widgets. Drag a left grip to move a
row. The rows stay in place while an animated line shows the drop position.
Release over another row to drop it. Cancel the drag or release
outside the rows to keep the original order. Controls keep their identity and
state and handle their own input.

`Move(from, to)` and grip drops use zero-based child indices, including
hidden children. `Move` places a row immediately. `OnMove` runs once after
the order changes.

::: example reorderable
:::

Try moving **Offset** before **Scale**. The modifier stack now adds 3 before
multiplying by 2, changing the output from 23 to 26.
