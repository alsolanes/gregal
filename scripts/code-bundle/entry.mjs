// Import only these browser APIs. The app supplies its own keymap and theme.
export { EditorState, EditorSelection, Compartment, StateEffect } from '@codemirror/state';
export { EditorView, keymap, lineNumbers, highlightActiveLine, highlightActiveLineGutter,
  highlightSpecialChars, rectangularSelection, drawSelection, dropCursor } from '@codemirror/view';
export { history, defaultKeymap, historyKeymap, indentWithTab, undo, redo, undoDepth, redoDepth } from '@codemirror/commands';
export { bracketMatching, indentOnInput, foldGutter, foldKeymap, HighlightStyle, syntaxHighlighting, StreamLanguage } from '@codemirror/language';
export { search, searchKeymap, openSearchPanel, closeSearchPanel, gotoLine, highlightSelectionMatches } from '@codemirror/search';
export { closeBrackets, closeBracketsKeymap, autocompletion, completionKeymap } from '@codemirror/autocomplete';
export { unifiedMergeView, getChunks, diff } from '@codemirror/merge';
export { tags } from '@lezer/highlight';

export { go } from '@codemirror/lang-go';
export { javascript } from '@codemirror/lang-javascript';
export { css } from '@codemirror/lang-css';
export { html } from '@codemirror/lang-html';
export { markdown } from '@codemirror/lang-markdown';
export { json } from '@codemirror/lang-json';
export { yaml } from '@codemirror/lang-yaml';
export { python } from '@codemirror/lang-python';
export { rust } from '@codemirror/lang-rust';
export { java } from '@codemirror/lang-java';
export { cpp } from '@codemirror/lang-cpp';
export { sql } from '@codemirror/lang-sql';
export { shell } from '@codemirror/legacy-modes/mode/shell';
export { powerShell } from '@codemirror/legacy-modes/mode/powershell';
export { toml } from '@codemirror/legacy-modes/mode/toml';
export { properties } from '@codemirror/legacy-modes/mode/properties';
export { csharp, kotlin, scala, dart } from '@codemirror/legacy-modes/mode/clike';
export { ruby } from '@codemirror/legacy-modes/mode/ruby';
