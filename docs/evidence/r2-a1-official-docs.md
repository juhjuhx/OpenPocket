# Gate A1 — 官方來源取證

擷取時間：2026-11-29T23:08:58+08:00（curl，Python urllib SSL 在此機失敗，改用 curl 取證）

## Docs home — https://opencode.ai/docs/ (52989 bytes raw)

-  with OpenCode course in consultation with our team. All the information in the course is free to read and watch, though some interactive features may require payment. Next Config Edit this page on GitHub (opens in a new tab) Copy as Markdown Copied Failed Copy page as Markdown Searc
- ooting Configure [ ] Agents [ ] Models [ ] Skills [ ] Themes [ ] Commands [ ] Plugins [ ] Providers [ ] Web search [ ] Network [ ] Snapshots [ ] Compaction [ ] Formatters [ ] References [ ] Attachments [ ] Tools [ ] MCP servers [ ] Permissions [ ] Policies [ ] Instructions [ ] Warming CL
- cker to run the server in a container. Connect OpenCode has built-in support for many LLM providers. You can connect to them directly in the TUI with /connect . See Providers to configure custom providers. If you’d like easy access to the best coding models, you can try out OpenCode Cons
- t for many LLM providers. You can connect to them directly in the TUI with /connect . See Providers to configure custom providers. If you’d like easy access to the best coding models, you can try out OpenCode Console . You can also try OpenCode Go , a $10/month subscription plan that gra
- can connect to them directly in the TUI with /connect . See Providers to configure custom providers. If you’d like easy access to the best coding models, you can try out OpenCode Console . You can also try OpenCode Go , a $10/month subscription plan that grants you access to the best cod
-  ] Config [ ] Migrate from V1 [ ] Enterprise [ ] Troubleshooting Configure [ ] Agents [ ] Models [ ] Skills [ ] Themes [ ] Commands [ ] Plugins [ ] Providers [ ] Web search [ ] Network [ ] Snapshots [ ] Compaction [ ] Formatters [ ] References [ ] Attachments [ ] Tools [ ] MCP servers

## Models — https://opencode.ai/docs/models (150025 bytes raw)

- ers [ ] Permissions [ ] Policies [ ] Instructions [ ] Warming Select Select Runs Defaults Free models Variants Options Aliases Reasoning Prompt caching Cache lifetime Compatibility Local Ollama LM Studio vLLM Compatible References Caveats Models Choose a model for the current session
- provider and model, not a variant. See Config for configuration locations and precedence. Free models Set OPENCODE_DISABLE_FREE_MODELS=1 (or true ) on the server process to hide free OpenCode models : Terminal Copy Copied Failed OPENCODE_DISABLE_FREE_MODELS= 1 opencode serve For the 
- . See Config for configuration locations and precedence. Free models Set OPENCODE_DISABLE_FREE_MODELS=1 (or true ) on the server process to hide free OpenCode models : Terminal Copy Copied Failed OPENCODE_DISABLE_FREE_MODELS= 1 opencode serve For the shared background server: Termina
- . Free models Set OPENCODE_DISABLE_FREE_MODELS=1 (or true ) on the server process to hide free OpenCode models : Terminal Copy Copied Failed OPENCODE_DISABLE_FREE_MODELS= 1 opencode serve For the shared background server: Terminal Copy Copied Failed opencode service set env OPENCODE_
- erver process to hide free OpenCode models : Terminal Copy Copied Failed OPENCODE_DISABLE_FREE_MODELS= 1 opencode serve For the shared background server: Terminal Copy Copied Failed opencode service set env OPENCODE_DISABLE_FREE_MODELS 1 Free means an opencode or opencode-go model wi
-  background server: Terminal Copy Copied Failed opencode service set env OPENCODE_DISABLE_FREE_MODELS 1 Free means an opencode or opencode-go model with no input price. These models disappear from the catalog and defaults; explicitly selecting one fails with Model unavailable . Signe

## Providers — https://opencode.ai/docs/providers/ (162085 bytes raw)

-  account needs Copilot Chat access. If GitHub reports no entitlement, sign up for Copilot Free or ask the organization to assign a Copilot seat, then connect again. OpenCode fetches the account’s current model list after login and whenever the active Copilot account changes. Ollama S
- the legacy Codex sign-in methods. Usage counts against your plan, so these models show no cost. Copy Copied Failed /connect /models Context limits By default, OpenCode caps the context window for these sign-ins below each model’s real limit. The caps match the defaults in Codex, so y
- ee Compatibility . variants Named variants with their own settings , headers , and body . cost Input, output, and optional cache pricing per million tokens. limit Context, input, and output token limits. disabled Removes the model from selection when true . See Models for selection, 
- odel from selection when true . See Models for selection, defaults, capabilities, limits, costs, and variants. Azure Azure’s standard catalog endpoint needs a resource name in addition to its credential. Set settings.resourceName once, then connect an API key or use the Microsoft Ent
- t’s inventory; the new account starts from the whole catalog. Deployments inherit limits, costs, and capabilities from their catalog models. Deployment names are their model IDs, in lowercase because Azure ignores case in names, for example azure/gpt-production . A deployment named a
- er model, such as gpt-6.1-sol deploying gpt-6-luna , shows that model’s name, limits, and costs. With the Azure CLI, OpenCode lists deployments through the Azure management API, which needs read access to the resource. If that fails, and always with an API key, it uses the resource’s

## Inference terms — https://opencode.ai/docs/console/api/inference/ (70682 bytes raw)

- API key or a service account key created in the Console . Paid models require the header. Free-tier chat models are only available from within OpenCode; other clients receive HTTP 403 , even with an API key. Use paid models or a Go subscription from other clients. " aria-label="Copy 
- ers. OpenAI Chat Completions Open models such as kimi-k3 , glm-5.3 , minimax-m3 , and the free models use the Chat Completions API. Terminal " \ -H "Content-Type: application/json" \ -d '{ "model": "glm-5.3", "messages": [{ "role": "user", "content": "Say hi" }] }'" aria-label="Copy 
- , "cache_write_1h" : 0 } } } Field Meaning cost US dollars charged to your balance. 0 for free models and for Go usage within its limits. With your own provider key, an estimate of what your provider charges, unless it reports its own; absent when the model has no price. opencode.bil
- s, unless it reports its own; absent when the model has no price. opencode.billing_source free , balance , go , go-plus , or byok (your own provider key). opencode.list_cost US dollars at the model’s price, including peak hours and long-context pricing. opencode.estimated true when c
-  Chat Completions OpenAI Responses Anthropic Messages Gemini System One OpenAI Embeddings Cost Inference API Console inference serves OpenAI, Anthropic, and Gemini-compatible APIs from https://opencode.ai/inference . Send a JSON POST request to the endpoint that matches the model’s A
- ves the decision and embedding models it includes at the same paths under /inference/go . Cost Every response reports what the request cost you, beside the usage its API already returns: in usage for OpenAI and Anthropic, and in usageMetadata for Gemini. Streams report it on the even

## v2 API — https://opencode.ai/v2/docs/api (1034454 bytes raw)

- l Config.Model.Capabilities object Field Type Required Description tools boolean Optional freeform Tool.FreeformFormat [] Optional input string [] Optional output string [] Optional temperature boolean Optional reasoning Config.Model.Reasoning Optional Config.Model.CostEncoded object
- .Capabilities object Field Type Required Description tools boolean Optional freeform Tool.FreeformFormat [] Optional input string [] Optional output string [] Optional temperature boolean Optional reasoning Config.Model.Reasoning Optional Config.Model.CostEncoded object Field Type Re
- alibaba" Model.Capabilities object Field Type Required Description tools boolean Required freeform Tool.FreeformFormat [] Optional input string [] Required output string [] Required temperature boolean Optional Model.Compatibility object Field Type Required Description reasoningField
- .Capabilities object Field Type Required Description tools boolean Required freeform Tool.FreeformFormat [] Optional input string [] Required output string [] Required temperature boolean Optional Model.Compatibility object Field Type Required Description reasoningField Model.Reasoni
- "file" Required uri string Required mime string Required name string | null Optional Tool.FreeformFormat "text" | "regex" | "lark" "text" | "regex" | "lark" Tool.TextContent object Field Type Required Description type "text" Required text string Required UnauthorizedErrorEncoded obje
- nt text from the current session context without mutating session history. Its tokens and cost count toward the session's totals. Parameter In Type Required Description sessionID path Session.ID Required Request body Type Required Description application/json object Required Status T

## OpenCode LICENSE — https://raw.githubusercontent.com/anomalyco/opencode/dev/LICENSE (1065 bytes raw)

```
MIT License Copyright (c) 2025 opencode Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions: The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software. THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```
