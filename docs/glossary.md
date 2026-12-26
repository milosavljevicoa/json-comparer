# Glossary

- **Document A / Document B** — The two JSON texts being compared. A is in pane 1, B is in pane 2.
- **Pane** — One of the three fixed areas of the screen. Panes 1 and 2 hold the documents; pane 3 holds the differences.
- **Focused pane** — The one pane that receives key presses.
- **Zoom** — Showing the focused pane on the full screen. Opening a pane means zooming it; it does not mean loading a file.
- **Node** — Any value in a document: an object, an array or a scalar.
- **Container** — A node that can hold other nodes: an object or an array.
- **Sibling** — A node that has the same parent container as another node.
- **Fold** — Hiding the contents of a container so that it takes one line. Folding never changes the document.
- **Comparison** — One run, started by the user, that finds the differences between document A and document B.
- **Difference** — One place where document A and document B do not match, identified by its path and kind.
- **Search** — Moving to the next line of the focused pane that contains a given text, ignoring letter case.
- **Sort keys** — Reordering the keys of every object in a document alphabetically. Values and array element order do not change.
- **Outdated differences** — Differences from a comparison that ran before document A or B was last edited or pasted.
