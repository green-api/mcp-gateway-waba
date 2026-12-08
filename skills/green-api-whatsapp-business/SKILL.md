---
name: green-api-whatsapp-business
description: Message customers through the official WhatsApp Business API (WABA) with the GREEN-API WABA MCP server - send approved message templates, reply inside the 24-hour customer service window, create and track templates through Meta review, and read incoming messages and delivery statuses. Use when the user works with a WhatsApp Business account connected to GREEN-API, or asks about WhatsApp message templates, template approval or the 24-hour window.
license: MIT
compatibility: Needs the GREEN-API WABA MCP server (https://mcp-waba.green-api.com/mcp) connected in the agent's MCP client and a WABA instance from console.green-api.com.
---

# WhatsApp Business by GREEN-API

GREEN-API connects an official WhatsApp Business API (WABA) number. Each connected number is an **instance** with an instance ID and an API token from [console.green-api.com](https://console.green-api.com). The GREEN-API WABA MCP server exposes it as `waba_*` tools.

WABA follows Meta's rules, which differ from regular WhatsApp: customers must be reached with approved templates first, free-form messages only work inside a 24-hour window, and there are no groups, polls, contacts, locations or message edits.

## Connect the MCP server

Skip this section if `waba_*` tools are already available.

- Server URL: `https://mcp-waba.green-api.com/mcp` (Streamable HTTP).
- Claude Code: `claude mcp add --transport http green-api-waba https://mcp-waba.green-api.com/mcp`
- Clients configured with JSON: `{"mcpServers": {"green-api-waba": {"url": "https://mcp-waba.green-api.com/mcp"}}}`
- Sign-in: on first use the client opens a GREEN-API page in the browser, where the user enters the instance ID and API token. After that, leave `instance_id` out of tool calls: the signed-in instance is used.
- Clients without browser sign-in can send the headers `X-Instance-Id` and `X-Api-Token` instead.
- Do not ask the user to paste the API token into the chat.

## Check the account first

Call `waba_get_state`. `authorized` means ready. Any other state (`notAuthorized`, `starting`, `blocked`, `sleepMode`, `yellowCard`) is fixed in console.green-api.com, not through the API: there is no QR code for WABA. An instance in `starting` usually becomes `authorized` within a few minutes.

`waba_get_state` is limited to one request per second. Do not call it in a tight loop.

## Chat IDs

Personal chats only: international phone number, digits only, plus `@c.us`. `+1 100 123-45-67` becomes `11001234567@c.us`.

## The 24-hour window

This is the rule that decides every send.

- A customer's message opens a 24-hour customer service window. Inside it, `waba_send_message`, `waba_send_file` and `waba_send_file_by_upload` reach the customer.
- Outside the window, or to start a new conversation, only `waba_send_template` with an APPROVED template works.

To decide, look at the customer's last incoming message with `waba_last_incoming_messages` (`minutes` up to 1440) or `waba_get_chat_history` for that chat. Less than 24 hours old: free-form is fine. Older or none: send a template.

## Send a template

1. `waba_get_templates` with `status` `APPROVED`. Template text is left out of the list to keep it short; large lists come in pages (pass `next_offset` back as `offset`).
2. `waba_get_template` with the chosen `template_id` to read the body and count its placeholders `{{1}}`, `{{2}}`...
3. `waba_send_template` with `chat_id`, `template_id` and `params`: one value per placeholder, in order.
4. Templates with an IMAGE, VIDEO or DOCUMENT header also need `media_type` and `media_url` (plus `media_filename` for documents). LOCATION and CAROUSEL templates take the raw `message` object. Quick-reply buttons can carry `postback_texts`.

Template messages are billed per message: MARKETING and AUTHENTICATION cost more than UTILITY. Before sending to more than a few customers, show the user the template, the recipient list and the parameter values, and get a clear yes.

## Create and manage templates

- `waba_create_template` submits a template to Meta. Required: `element_name` (lowercase letters, digits and underscores), `language_code` (for example `en`, `en_US`, `pt_BR`), `category` (`MARKETING`, `UTILITY` or `AUTHENTICATION`), `template_type` (`TEXT`, `IMAGE`, `VIDEO`, `DOCUMENT` or `CAROUSEL`), `vertical` (what the template is for, up to 180 characters) and `content` with placeholders `{{1}}`, `{{2}}`...
- `example` must repeat `content` with every placeholder filled in. It is required for every category except AUTHENTICATION, and AUTHENTICATION templates need one OTP button.
- A new template is `PENDING` until Meta reviews it. Check the status with `waba_get_templates`: `APPROVED` can be sent; `REJECTED`, `FAILED`, `PAUSED` and other statuses cannot.
- `waba_edit_template` works only on `REJECTED`, `APPROVED` or `PAUSED` templates, and sends the template back to `PENDING`.
- `waba_delete_template` removes every language version of a template name; `waba_delete_template_by_id` removes one version. Deleting cannot be undone: confirm with the user first.

## Send inside the window

| Task | Tool | Limits |
|---|---|---|
| Text | `waba_send_message` | Up to 20000 characters |
| File from a public URL | `waba_send_file` | Images 5 MB, audio and video 16 MB, documents 100 MB |
| Local file | `waba_send_file_by_upload` | Same limits; returns a temporary `urlFile` |

A returned `idMessage` means the message was accepted. Delivery and read statuses arrive later as notifications and in `waba_last_outgoing_messages`.

## Read messages

- Recent messages: `waba_last_incoming_messages`, `waba_last_outgoing_messages` (`minutes`, default 60, max 1440).
- One chat: `waba_get_chat_history` with a small `count` (default 50, max 100). One message: `waba_get_message`.

### Notification queue

1. `waba_receive_notification` returns one notification: an incoming message, a template button reply or a delivery status.
2. Handle it, then call `waba_delete_notification` with its `receiptId`. Until then the same notification comes back.
3. Repeat until the queue is empty. Notifications are kept for 24 hours.

If notifications never arrive, check `waba_get_settings`: with a webhook URL set they are delivered there instead, and `incoming_webhook` must be on for incoming messages. Ask the user before changing settings with `waba_set_settings`: another system may depend on the webhook.

## Outgoing queue

`waba_show_messages_queue` lists messages still waiting to be sent. `waba_clear_messages_queue` drops all of them: confirm with the user first.

## Errors

- HTTP 429: too many requests for this instance. Sending methods allow 50 per second; state and settings allow 1 per second. Wait a second and retry once.
- Meta delivers free-form messages only inside the 24-hour window. If the customer has not written in the last 24 hours, send a template instead.

## Links

- [WABA MCP server](https://green-api.com/en/waba/docs/integration/mcp/)
- [WABA API documentation](https://green-api.com/en/waba/docs/api/)
- [The 24-hour customer service window](https://green-api.com/en/waba/docs/faq/customer-care-window-in-waba/)
