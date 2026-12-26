# Comparison

- A comparison runs only when the user asks for it, and only when both documents are valid.
- Key order in objects does not matter. Element order in arrays does.
- Numbers are compared by exact value: `1` equals `1.0`, and long numbers that differ in any digit are different.
- `null` and an absent value are different things.
- A key or array element present in only one document is reported as missing in the other.
- Differences are grouped by kind. Within a kind, they follow document A's order, then the items found only in B.
- Editing or pasting a document makes the existing differences outdated. They stay visible and are marked. Sorting keys does not make them outdated.
