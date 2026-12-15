# Gregal on desktop

[Català](workspace.ca.md) · [Manual](manual.md) · [Local models](local-models.md) · [Shared server](server.md)

The sidebar opens **Code**, **Winds**, **Studio**, **Docs**, **News** and **Persistent**. You can design a poster, write a document or edit source files without making any model calls.

## Set up another computer

1. On Windows x64, choose `Gregal-Setup-…-x64.exe` to install or `Gregal-Portable-…-x64.exe` to run without an installer. Both include the Gregal backend and use the current user’s profile. Provide the inference service and model weights separately.
2. On first launch choose **Your server**. An administrator can return to this screen from **Switch provider** in preferences. If you have a `.gregal-local.json` connection, use **Open a connection file** and check the address.
3. Choose Halogen, Ollama, llama.cpp, LM Studio or a compatible service. Enter an HTTP or HTTPS address with `localhost` or a private IP, port and `/v1`. For Halogen on this computer, try `http://127.0.0.1:8731/v1`. Use the server’s private address for a different machine. The address `127.0.0.1` always refers to the computer running the Gregal service.
4. Choose **Check models**. Pick a chat model and optionally an image model. **Test tools** checks whether the model can request a simulated tool and use its reply. A successful check uses two chat requests. It runs no commands and sends no files. A model that fails the check may still work for writing.
5. Choose **Download connection** to repeat the setup elsewhere, then **Use these models** to activate your selection. Share only the connection file within your team. It contains the address, service type and model IDs. It carries no keys, preferences, conversations or files.

Local discovery is for trusted endpoints with no keys or redirects. HTTP traffic is unencrypted. Configure authenticated providers separately. Keep `config.yaml`, personal data and credentials out of the installation package. For DeepSeek or a gateway, use the model ID your provider exposes. You can keep your own server’s existing model names.

### From the terminal

The examples assume `gregal` is on PATH. Use `.\gregal.exe` in PowerShell for a binary in the current directory. Run the first command to list model IDs. Substitute your own address and model IDs. Omit `--image` for a text-only setup.

```sh
gregal config local --url http://127.0.0.1:8731/v1
gregal config local --url http://127.0.0.1:8731/v1 --model halogen-qwen3.8-flash-next --image flux2-klein-4b --export team.gregal-local.json
gregal config local --profile team.gregal-local.json --probe
```

On a fresh computer **before first launch**, you can create the configuration directly from the connection file. Gregal checks the catalogue again and stops if a configuration file already exists.

```sh
gregal config local --profile team.gregal-local.json --lang en
gregal --check-config
```

To try a separate configuration, append `--config trial.yaml` to both commands. For a source build see [Getting started](getting-started.md). When using a remote Gregal service, upgrade the server too. The features available depend on which version serves the UI and API.

## Give Persistent a long task

1. Choose **New task**. **Writing** produces a draft without project tools. **Inspect** can search and read the project. **Code** also supports edits and commands with individual confirmations.
2. Set an objective and up to six verifiable criteria. For example, ask it to fix rounding on invoices, add a test covering negative amounts and cite the file and line it changed.
3. Pick the worker and reviewer. You can look up the models available on configured local endpoints. Both roles can use the same model. Each review starts with a fresh conversation. These choices leave your normal chat model in place.
4. In the terminal settings, disable shell access or require a specific check such as `go test -count=1 ./...`. With editing tools disabled, the model can read and request only the chosen check. Tests execute project code and can write files. Review each request before authorizing it.
5. Choose how many rounds and minutes to allow. The configured step and cost limits still apply. Start the task. You can add instructions, pause, resume or stop it.

Each round records results and reviewer feedback. To finish, a task needs an explicit verdict with evidence matching its criteria. A required check must pass after the last edit. Inspect the citations and results. Model judgments can be wrong.

- Open **Activity** to follow recent operations and see when the service will retry a model call. This temporary log omits tool output and command text. The result, reviews and evidence remain available after the run.
- Each approval is for one specific action. Hard safety blocks remain in place.
- If the task stalls, lacks evidence, needs input or reaches a limit, review the reason and add guidance or adjust its allowance before resuming. Verification-only tasks keep editing tools disabled.
- You may close the panel. Keep the backend running. Minimize the desktop app when it hosts the backend. After restarting the backend, manually resume the saved task. Old approvals cannot be reused.

## Code and Winds

In **Code** open the project files. Use `Ctrl+P` to search paths, `Ctrl+G` to jump to a line, `Ctrl+F` to search text and `Ctrl+Enter` to send a selection to the composer. Review the diff and confirm before saving. If another editor changed the file, you can copy the draft, reload or merge edits on separate lines. Review the result again. Direct editing supports UTF-8 files of up to 2 MiB and follows project permissions. In the explorer, use **New file** to draft a file in an existing folder. Review and confirm the save with `Ctrl+S`. If another file appeared in the meantime, **Change path** keeps your draft. Exclusive creation requires a filesystem that supports hard links.

In **Winds**, try `/draft Invite families to a drawing workshop on Saturday the 23rd at North Hall. Tickets cost €19.` Drafting uses the brief and recent revisions of the same draft. Check names, numbers and dates. Send it to Docs, adapt it into a poster or start a review in Persistent. Check the task form before starting.

**Crews with assigned files.** Members work on project copies. On Linux servers with Bubblewrap they can run checks in an isolated shell. Without this isolation a crew can perform basic file operations in the copy. In an interactive Code team each host command requires one-time approval and may have effects outside that copy. Unattended Winds crews with assigned files cannot give that approval. To verify the integrated project, choose a check in Persistent and review it before granting permission.

## Studio

**Create with AI** turns a brief into four editable options. Try “A poster for the *Books on the River* fair, Girona, May 18 at 11 am. Free entry” with “Japanese woodcut, floating books, red accents” as the style.

1. Choose one page or a carousel of up to eight pages. Include the size in the brief, for example “Poster A4”, “Card 9 × 5 cm” or “Banner 1200 × 628 px”. Studio converts paper sizes at 300 ppi. Your manual size selection takes priority. The displayed chat model receives the brief, style and visual cues. It proposes copy, colors and a medium. A second request asks for two cover layouts with positions and styles for each element. Studio checks fit and contrast, adds variations and falls back to local composition when necessary.
2. With **If needed · AI decides**, Studio may request one cover illustration from the indicated image model. You can also choose **Always** or **No image generation**. To use your own photo, paste or drop it and select **Use my photo in the design**. The model receives colors and composition cues. The photo is processed on your device. **Find posters** sends the query to Wikimedia Commons. Check the source and use the visual cues for inspiration.
3. Use **Refine** to describe a change. For an AI layout, lock positions, typography or colors. **Review copy** lets you edit each page or request proofreading. Check names, times and prices. Single-page menus and schedules support up to twelve entries as separate layers.
4. **Save template** saves a copy including pages and images to your profile. Open **My templates** to find it by name and start a new design. The original stays intact. The library holds up to 512 templates or 256 MiB, separately from your projects. You can also download editable files and reopen them.

**Surprise me** creates variations locally without a model. You can also pick a classic or start blank.

### Editing and export

- Drag on empty space or hold Shift while selecting layers. Align, distribute and resize the group. `Ctrl+D` duplicates, the arrow keys move and `Ctrl+Z` undoes the last action.
- Double-click a photo to adjust cropping, rotation, mask and colour. Compare with the original before applying.
- In the text editor, change each field or ask the displayed model for suggestions. Only the brief and editable text fields go to that model. You can send up to 32 fields. Open **Changes** to compare each suggestion with the original. Choose **Restore** on a field to keep its original wording or **Reset all** to start over.
- Open **Projects** to save to your profile and continue on another computer connected to the same server and account. This also stores the photos on the server. You can turn on autosave for the open project. It stops when you close the studio or switch projects. If two windows change the same version, save the second as a copy before opening the original again.
- **Pages** lets you add, duplicate and reorder up to 64 pages and present them full screen. Copy layers between pages, repeat them throughout a design and add shapes, photo masks, gradients, shadows and outlines.
- **Bulk create** takes a Gregal Docs sheet or pasted CSV or TSV data. Map each column to a text layer or use placeholders like `{{Name}}`. Preview the results before creating a page for each row.
- Download all pages as PNGs in a ZIP or choose PowerPoint. Editable slides keep text and basic shapes editable. Fonts and some effects may differ between viewers. Image slides preserve each page’s appearance.
- Use `Ctrl+P` to print one or all pages to PDF. **Reflow layers** adapts a copy to the paper size. Check the text and photo resolution in the preview. Choose 150 or 300 ppi and, if your printer requires them, 3 mm bleed and crop marks. The PDF contains a flattened RGB image.
- To keep the design on this device only, use `Ctrl+S` to download a `.gregal-design.json` file with editable layers and embedded images. PNG and JPEG are flat images. When opened from Docs, the insert action places a flat copy into the document. Keep the project for later changes.

## Gregal Docs

Choose **Docs**, then a template, a blank file or `Ctrl+O`. You can also drop files on the Docs home screen. Original files stay intact. Organize Gregal copies in folders, star favourites and recover deleted files from trash. Check whether you are in your personal space or a shared project.

| Type | Editing | Interchange |
| --- | --- | --- |
| Document | Styles, outline, typography, lists, tables, links, images, headers, footers and numbering | DOCX, ODT, Markdown, TXT |
| Spreadsheet | Multiple sheets, formulas, number formats, filters, sorting, charts, widths and row or column changes | XLSX, ODS, CSV, TSV |
| Presentation | Slides, notes, images, charts, tables and `F5` to present | PPTX, ODP |

`Ctrl+S` saves now, `Ctrl+Shift+S` saves a copy and `Ctrl+P` prints. Desktop can save PDF directly. Text editing uses a continuous page. Check PDF or print preview for actual page breaks. While presenting, `N` displays notes on the same screen, `B` blacks out the screen and `L` enables the pointer.

- In a spreadsheet, **Summary table** groups by one or two dimensions for sums, averages or counts. Add a chart if needed. Formula-based summaries update with the source cells. The preview flags fixed values for large or filtered datasets and ambiguous criteria.
- Slide exports keep supported charts and their data editable in PPTX and ODP. Impress exports support up to eight series and 500 categories, with one series for pie and doughnut charts. Unsupported plots export to ODP as data tables.
- **Review** lets you select text and press `Ctrl+Alt+M` for a comment or `Ctrl+Alt+J` to suggest replacing up to 480 selected characters in a single style. **Rewrite with Gregal** sends only this passage to the indicated model. Edit the alternative, submit it and accept it separately. If the paragraph changes, select it again.
- **Version history** lets you name a checkpoint. Compare it with the current file and recover individual passages, cells or slides. The comparison UI saves a backup before applying selected changes.
- **The Docs assistant** can receive the contents of the document. Choose between questions and editing. Review changes and undo the turn if needed. Photo search is optional.
- **Interoperability** depends on the files you use. Test copies before migrating. Macros, specialized formulas, embedded objects, tracked changes from other programs and complex layouts can be lost. CSV and TSV export data from the chosen sheet. View filters leave the original rows in the workbook. Charts may look different. Presentation notes are excluded from PDF.

## News

Type `/news Girona` or “Create a news section about Girona” in Code or Winds. Review the topic, edition, illustration and interval. Confirm to create the section.

- Search editions send your topic to Google News and Bing News RSS services. **Catalan press · local filter** downloads the ARA and VilaWeb feeds and filters on your Gregal server. Illustrations are drawn in the app. External images are optional. Opening a story takes you to the source.
- Follow up to 12 topics. The running backend checks for due sections even when the panel is closed. Pick an interval between 15 minutes and a day, pause or refresh manually. Check the date and availability indicator if a source fails.
- Save up to 160 links, filter by unread or choose **Send to Docs** for an editable press review with the selected headlines, dates, outlets and links. This operation uses no model.
