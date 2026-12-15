# Security

Use [GitHub private vulnerability reporting](https://github.com/alsolanes/gregal/security/advisories/new) for security issues. Include the affected version, platform, impact and a minimal reproduction with synthetic data. Keep credentials, private documents and exploit details out of public issues.

Gregal runs tools on the host machine. Review tool permissions, MCP servers, shell commands, and approvals before enabling autonomous execution. Use a dedicated workspace and operating-system account for untrusted projects.

Keep the server on loopback for local use. Remote access requires authentication and a TLS proxy. Model providers receive prompts and the project content attached to them; web, GitHub, Telegram, and MCP integrations contact their configured services. Conversations, memory, credentials, and checkpoints may be stored locally. Do not publish runtime data with source code.

## Built-in protections

- **Other websites cannot call your Gregal.** A request to `/api/*` that the browser marks as coming from another site is refused (403). A server without a key only answers to this machine's own names (`localhost`, `127.0.0.1`, `::1`), which stops DNS rebinding. Behind a proxy or a tunnel, protect it with a key or declare its name with `GREGAL_PUBLIC_URL` or `GREGAL_ALLOWED_HOSTS` (hosts separated by commas). Clients that are not browsers (the desktop and Android apps' own requests, the terminal, Telegram) and the Chrome extension are not affected.
- **What the agent builds runs apart from Gregal.** Project previews (`/p/…`) are served sandboxed on an opaque origin and can only be framed by Gregal itself. A keyless server signs their links with a random key kept next to its session tokens. The page works like on any hosting, but it cannot use the API or read what the app keeps in the browser. Model output is rendered without letting it add attributes or scripts to the page.
- **Keys stay out of the agent's reach.** The agent never reads or writes Gregal's own key stores, in any mode and whatever the config says: provider keys, session tokens, passwords, MCP OAuth tokens, the connections vault and the push service account. Personal credential files need your explicit approval every time, also in autonomous mode: SSH keys, cloud credentials, browser password stores, `.env` files outside the project, and Gregal's `config.yaml`. They are refused wherever nobody can answer: read-only mode, plans, subagents, crews, flows and headless runs. For file tools the check is exact. For shell commands it reads the text of the command, which is a mitigation and not a boundary.
- **External content is data.** What web pages, searches, the browser, email, the calendar, connectors, GitHub and MCP servers return reaches the model marked as third-party content, and the system prompt tells it not to follow instructions found there. This lowers the risk of prompt injection but does not remove it, so approvals stay the real barrier.
- **Telegram is closed by default.** Without `telegram.allowed_users` (or an account with a `telegram_id`) the bot serves nobody. It only tells each person their id so you can add it.

Known limits:

- On a shared computer, other accounts of the same machine can reach a keyless local server on its loopback port.
- Any Chrome extension the user has granted access to `127.0.0.1` is trusted like Gregal's own.
- An MCP server you install is trusted for its tool descriptions.

Release maintainers must configure distribution and update endpoints. Automatic updates require an explicitly configured release channel.
