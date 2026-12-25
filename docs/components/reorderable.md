# Reorderable

`reorderable.New` stacks ordinary widgets. Drag a left grip onto another row to
move it. The controls keep their state and handle their own input. Cancel the
drag or release outside the rows to keep the original order.

`Move(from, to)` and grip drops use zero-based indices in `Kids`, including
hidden children. `OnMove` runs once after the order changes.

Set `Tooltip` to show a hint when the pointer rests on a grip.

::: example reorderable
:::

Try moving **Offset** before **Scale**. The modifier stack now adds 3 before
multiplying by 2, changing the output from 23 to 26.
