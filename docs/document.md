# Document

- A document starts empty. The user fills it by editing or pasting; each paste replaces the whole document.
- Documents are never saved. They are lost when the app closes.
- A document is empty, valid or invalid. Repeating a key within one object makes it invalid.
- An invalid document keeps the user's text exactly, so that they can fix it. It cannot be folded, sorted or compared.
- A valid document is reformatted with consistent indentation. Key order and the way numbers are written do not change.
- Sorting keys changes the document itself. It applies to objects at every depth, including those inside arrays.
- Abandoning an edit leaves the document unchanged.
