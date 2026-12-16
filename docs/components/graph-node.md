# GraphNode

`ui/nodes` builds nodes with sockets, controls, canvas coordinates, and
optional change callbacks.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `title` | `string` | Node header text. |
| `Inputs` | `[]nodes.Socket` | Name, type, optional input value. |
| `Outputs` | `[]nodes.Socket` | Name and type. |
| `Location` | `[2]float64` | Canvas position. |
| `Width` | `float64` | Node width; defaults to 140. |
| `Kind` | `string` | Header color key; unknown uses fallback. |
| `Color` | `*core.Color` | Explicit color overrides `Kind`. |
| `Collapsed` | `bool` | Starts with the node collapsed. |
| `Controls` | `[]nodes.Control` | Button, checkbox, dropdown. |
| `OnChange` | `func(*kit.Node, string, any)` | Node change callback. |

Construct with `nodes.GraphNode(title, nodes.GraphNodeOpts{...})`.
Dropdown controls use `Options` and `Index`; checkboxes use `Checked`.
Sockets are displayed outputs, controls, then inputs. Helpers include
`GraphNodeLocation`, `SetGraphNodeLocation`, `GraphNodeInputs`,
`GraphNodeOutputs`, `GraphNodeInputValue`, `GraphNodeControlValue`,
`SetGraphNodeSelected`, and `SetGraphNodeCollapsed`.

## Examples

### Value and math nodes

Shows socket values and a dropdown control on a converter node.

::: example graph-node
:::

### Collapsed color node

Changes the kind and width, and starts with the node collapsed.

::: example graph-node alternate
:::
