---
title: "Logs"
weight: 19
description: "Watch one node's live Xray log stream, filter it by level, inbound, and text, then pause, download, or clear the view."
adminOnly: true
---

The **Logs** page, under **Monitoring & Logs** in the sidebar, shows the live Xray log stream of one selected node. It is a live view for following what the core is doing now — for example right after a restart or a configuration change — not a searchable archive of old logs. What Xray writes in the first place is set in the **Log** section of [Xray core settings](../xray-core/); current panel and node problems are listed in [Diagnostics](../diagnostics/).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/xray-logs">Open Logs</a></p>

## Step 1: Choose the node and read the stream status

{{< panel-shot "logs-stream" "Step 1: Choose the node and read the stream status" >}}

1. The node selector in the toolbar chooses whose Xray log you watch. It shows the node name, or its address when the node has no name, and the page starts on the first node in the list. If there are no nodes, the selector shows **No nodes** and stays disabled.
2. Switching the node empties the current lines and opens a new stream for the newly selected node; lines from two nodes are never mixed.
3. The band at the top summarizes the lines the page currently holds: **Log stream** is the total held, **Visible** is how many pass the current filters, and **Errors** and **Warnings** count those levels. The **Levels** distribution breaks the held lines down into **Errors**, **Warnings**, **Info**, **Debug**, and **Other**.
4. **Socket** shows the stream connection: **Connecting...**, **Connected**, **Closed**, or **Not Connected**, with **Auto-scroll: On** or **Auto-scroll: Off** underneath. While the stream is paused, **Paused** replaces the socket status here.

The page holds at most the latest 500 lines; older lines drop out of the view as new ones arrive, so the counts above describe those held lines, not everything the node has ever logged. If the socket drops, the page retries the connection up to 10 times, once a second. If it still shows **Closed**, reload the page, or switch to another node and back — selecting the already selected node again does not reopen the stream.

## Step 2: Filter by level, inbound, and text

{{< panel-shot "logs-filters" "Step 2: Filter by level, inbound, and text" >}}

1. The **Levels** control filters by level: **All**, **Errors**, **Warnings**, **Info**, or **Debug**. Lines classified as **Other** have no filter of their own and appear only under **All**; successful-looking lines (badge **OK**) count as **Info**.
2. The inbound selector starts on **All Inbounds**; each option is an inbound tag with its protocol, such as `tag (protocol)`. Choosing one keeps only lines whose text contains that tag, so a line that never mentions the tag disappears even if the inbound produced it. The selector is disabled while the inbound list loads, and when there are no inbounds.
3. The search box (**Search logs (UUID, username, email, inbound tag...)**) keeps lines matching the text you type and highlights the matches. The **Aa** button toggles **Match case** and the underlined **ab** button toggles **Match whole word**; both are off by default, so search is case-insensitive and matches inside longer words.
4. The filters combine: a line must pass the level, inbound, and search filters together to stay visible. The **×** button in the search box clears the search text and also resets the inbound selector to **All Inbounds**; the level filter is not reset.

When nothing matches, the view shows **No logs match your search filter** if any filter is active, and **No logs available** when the stream simply has not delivered lines yet. An empty **Debug** filter usually means the core is not logging at debug level — check **Log Level** in [Xray core settings](../xray-core/) before assuming the node is silent.

## Step 3: Read the lines

Each line shows three things: its sequence number in this page session, a level badge, and the raw log text. The numbers keep increasing while the page is open, including after **Clear** and after switching nodes, so a gap in the numbers means lines were filtered out or dropped, not that the node skipped them.

The badge is the panel's classification of the line, not a severity the node reported separately:

| Badge | Meaning |
| --- | --- |
| **ERROR** | The line carries an explicit `[error]`, `[fatal]`, `[panic]`, or `[critical]` marker, or mentions an error, failure, exception, fatal, panic, or critical condition. |
| **WARN** | The line carries `[warning]` or `[warn]`, or mentions a warning or something deprecated. |
| **OK** | A startup or success line, such as the Xray version banner, the core starting, a connection succeeding, or a service stopping. Counted under **Info**. |
| **INFO** | The line carries `[info]`, or mentions info or information. |
| **DEBUG** | The line carries `[debug]`, or mentions debug, trace, or verbose. |
| **LOG** | Anything else. Counted under **Other** and visible only with the **All** level filter. |

An explicit bracketed marker wins over the keyword rules. Because the rest is keyword matching, a harmless line that merely contains the word "error" — for example in a domain or a remark — is still badged **ERROR**; read the text before treating a count as a failure count. The header above the lines repeats the socket status, a **Paused** badge while paused, and **Lines** as visible lines over held lines.

## Step 4: Pause, wrap, download, and clear

1. **Wrap lines** is on by default and wraps long lines to the width of the view. Turn it off to keep each line on one row and scroll sideways instead.
2. **Pause** freezes the view so you can read older lines without it jumping. The stream itself keeps running: arriving lines are buffered (up to the same 500-line limit) and **Resume** flushes them into the view at once.
3. Scrolling up turns auto-scroll off and shows a **Jump to latest** button; click it, or scroll back to the bottom, to follow new lines again.
4. **Download** saves the currently visible — that is, filtered — lines as a plain-text file named `xray-logs-<node id>-<timestamp>.txt`, without badges or sequence numbers. It is disabled when no line is visible. Filter first if you want only one user's or one inbound's lines in the file.
5. **Clear** empties the view and the paused buffer. It does not delete any log file on the node and does not stop the stream; new lines keep arriving. It is disabled when the view is already empty.

{{< callout type="warning" >}}
Log lines can contain client IP addresses, usernames, emails, and UUIDs, and a downloaded file contains exactly the lines you filtered. Treat the file like user data when you share it for support.
{{< /callout >}}

## What the node writes, and retention

The stream carries the selected node's Xray output; how much of it exists depends on the **Log** section in [Xray core settings](../xray-core/) for that node's configuration target:

- **Log Level** (`none`, `debug`, `info`, `warning`, or `error`) decides how much the core reports. At `warning` or `error` there are no info or debug lines to filter for.
- **Access Log** and **Error Log** choose where those logs go: **Empty**, `none`, or the default file (`/var/lib/rebecca/xray-core/access.log` and `/var/lib/rebecca/xray-core/error.log`).
- Each of those files has its own auto-clear choice: **No auto clear**, **Auto clear every 1 hour**, **Auto clear every 3 hours**, **Auto clear every 6 hours**, or **Auto clear every 24 hours**. This file cleanup is separate from the **Clear** button, which only empties this page's view.
- **DNS Log** adds DNS logging, and **Mask Address** (`quarter`, `half`, or `full`) masks addresses in the log output.

There is no date or history search on this page: once a line falls out of the 500 lines the page holds, the page cannot bring it back. If you need a record of an incident, **Download** the filtered lines while they are still visible.

## Permissions

The **Logs** entry and the page itself require the **Xray** section permission; without it the page shows **You do not have permission to view Xray logs.** The data behind the page is stricter: the node list and the log stream require **Full access**, or a **Sudo** admin with the **Node operations** sudo permission, and the inbound list requires the **Xray and inbounds** sudo permission. A sudo admin therefore needs the **Xray** section plus both sudo permissions to use the whole page; an admin who sees the page but gets a **Closed** socket or an empty node selector is usually missing one of them. Section and sudo permissions are assigned in [Admins](../admins/).
