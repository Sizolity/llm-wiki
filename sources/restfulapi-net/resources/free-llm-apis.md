<!-- 来源: https://restfulapi.net/free-llm-apis/ | 分类: Resources | 原站标题: Free LLM APIs for Developers: Quotas, Pricing and Local Models | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# Free LLM APIs for Developers: Quotas, Pricing and Local Models

An LLM API lets your application send prompts to a large language model and receive responses. You can use it to build a chatbot, summarize documents, generate text or extract information. Several providers offer free access within usage limits, so you can try these features before paying. You can also run a model on your own computer and access it through a local API, provided your hardware can run it.

This guide compares Gemini API, Groq, OpenRouter and Cloudflare Workers AI, along with two options for running models locally: Ollama and LM Studio. For each option, we explain what it offers, its limitations and when to choose it. We also show how to handle usage limits and test retry behavior locally without using your free allowance. Prices are in USD and were checked on October 22, 2026.

## 1. Which Free LLM API Should You Choose?

Start with what you want to build. Gemini API gives you access to Google’s Gemini models. Groq hosts a selection of open models, so you can use them without running your own server. OpenRouter lets you try models from several providers through one API. Workers AI is worth considering if your application already runs on Cloudflare Workers.

If you want to run a model on your own computer, consider Ollama or LM Studio. Ollama suits developers who prefer the command line, while LM Studio provides a graphical interface for downloading models and starting a local API server.

[![Compare Gemini, Groq, OpenRouter, Cloudflare Workers AI, and Ollama or LM Studio by practical uses, features, free limits and paid costs; includes retry and fallback guidance.](../images/0563d994f4-free-llm-api-provider-decision-colorful-vector.svg)](https://restfulapi.net/wp-content/uploads/free-llm-api-provider-decision-colorful-vector.svg)

Before choosing, check whether the model handles your task well, whether the free limits cover your expected usage and whether the provider’s data policy suits the information you will send. Also check what you would pay after reaching the free limit. A generous free allowance is useful only if the service meets your needs.

## 2. Gemini API: Built-in Search, File Inputs and Python Execution

Gemini is worth trying if your application needs to understand documents or media, search for current information or perform calculations. Its built-in tools can save you from connecting a separate search service or code runner, although support varies by model.

Choose a model from the [model catalog](https://ai.google.dev/gemini-api/docs/models) and try your prompts in [AI Studio](https://aistudio.google.com/). Check the [rate limits](https://ai.google.dev/gemini-api/docs/rate-limits) before integrating it: a model’s free allowance does not include every tool. Features and prices below were checked on October 22, 2026.

| Feature | Useful for | Limitation |
| --- | --- | --- |
| **Google Search grounding** | [Grounding with Google Search](https://ai.google.dev/gemini-api/docs/google-search) can find current web information and return source citations for a research assistant. | Availability and billing vary by model. For `gemini-3.1-flash-lite`, Search grounding is not included in the free API tier; testing it in AI Studio is a separate option. |
| **Built-in Python execution** | The [code execution tool](https://ai.google.dev/gemini-api/docs/code-execution) can calculate results or process data, then use the output in its answer. | Runs Python, not Java or JavaScript. Choose a model that supports the tool; access to a model alone does not establish access to every feature. |
| **Document and media inputs** | The [Files API](https://ai.google.dev/gemini-api/docs/files) lets you upload supported documents, images, audio and video—for example, to summarize a recording. | File-size limits and supported input types vary. Uploading a file does not make it usable by every model. |
| **Automatic context caching** | [Implicit caching](https://ai.google.dev/gemini-api/docs/caching) can reduce paid input costs when requests repeat a long document or instructions. | Minimum input sizes apply, and cache hits are not guaranteed. This is a potential saving on paid usage, not an extra free allowance. |
| **Free model allowance** | Lets you prototype with eligible models without paying token charges within the allowance. | Request and token limits depend on the model and project. Built-in tools may have different access rules or charges. |
| **Paid pricing example** | Google’s [standard pricing for `gemini-3.1-flash-lite`](https://ai.google.dev/gemini-api/docs/pricing) is **$0.25 per million input tokens** for text, images and video, and **$1.50 per million output tokens**, including thinking tokens. | Audio, tools and caching have separate prices. These rates do not apply to every Gemini model. |
| **Data-use terms** | Standard paid-tier data is marked as not used for product improvement in Google’s pricing table. | Free-tier data may be used for product improvement. Read the applicable terms before sending confidential documents. |

## 3. Groq: Fast Responses from Hosted Open Models

Groq focuses on generating responses quickly from models such as GPT-OSS. It runs the models for you, removing the need to set up and maintain a GPU server. You select a model from its [supported catalog](https://console.groq.com/docs/models), rather than uploading any model you want.

For a chatbot, faster generation can reduce the time users spend waiting for a reply. Groq also supports OpenAI-compatible clients, which can make an initial integration easier. Its free plan still has request and token limits shared across your organization. Features and prices below were checked on October 22, 2026.

| Feature | Useful for | Limitation |
| --- | --- | --- |
| **High token-generation speed** | Groq lists **1,000 tokens/second** for GPT-OSS 20B, making it a candidate for applications that generate longer responses. | This is Groq’s published figure, not our benchmark or a guaranteed end-to-end response time. Prompt processing, network time and model quality still affect the experience. |
| **OpenAI-compatible requests** | Groq’s [compatibility guide](https://console.groq.com/docs/openai) explains how to reuse an existing client with a Groq key and the base URL `https://api.groq.com/openai/v1`. | Compatibility is partial. For example, the guide lists `logprobs`, `logit_bias` and `messages[].name` as unsupported fields that produce a 400 error. |
| **Hosted Whisper transcription** | You can use `whisper-large-v3-turbo` to turn recordings into text without running Whisper locally. Its listed paid rate is **$0.04 per audio hour**. | Audio allowances use seconds per hour/day, so your text-token allowance does not describe transcription capacity. Check the model’s file limits too. |
| **Organization-wide free limits** | The [rate-limit documentation](https://console.groq.com/docs/rate-limits) explains request, token and audio limits, helping you identify which allowance your application will reach first. | Limits are shared across the organization, not allocated independently to each user. The model catalog’s Developer-plan limits should not be mistaken for free-plan limits. |
| **Paid pricing example** | GPT-OSS 20B lists **$0.075 per million input tokens** and **$0.30 per million output tokens** for standard paid usage. | These are token prices, not a promise of free capacity or the price of every model. Preview models may be discontinued at short notice. |
| **Discounted batch processing** | The [Batch API](https://console.groq.com/docs/batch) offers a **50% discount** for supported asynchronous workloads, such as evaluating many prompts or processing records in bulk. | Requires Developer-plan access, so it is not a free-tier benefit. Results arrive later rather than during a live chat; batch files also require data retention. |
| **Inference data handling** | Groq’s [data policy](https://console.groq.com/docs/your-data) says ordinary inference inputs and outputs are not retained by default. | Usage metadata is retained. Batch jobs and some other features require storage, and reliability or abuse investigations can involve temporary input/output logging. Review the available data controls. |

## 4. OpenRouter: Compare Models Through One API

With OpenRouter, you can switch between models from different providers without building a separate integration for each one. Its [model catalog](https://openrouter.ai/models) brings those options together, making it useful when you want to compare answers, prices or capabilities before committing to a provider.

OpenRouter routes your request to the provider that runs the model. That gives you more choice, but also means checking where your prompts go and which controls your plan includes. The free plan covers a smaller selection of models and fewer routing controls than paid plans. Details below were checked on October 22, 2026.

| Feature | Useful for | Limitation |
| --- | --- | --- |
| **One API for multiple model providers** | Try different models through the same integration instead of managing a separate API for each provider. | A shared request format does not make models interchangeable. Context limits, supported inputs, JSON output and tool support can differ. |
| **Free-model access** | The Free plan advertises **50 requests per day** across its eligible free selection, allowing small experiments without a token bill. | This is not access to the entire paid catalog. Free capacity can run out, and adding API keys does not increase your allowance. |
| **Ordered model fallbacks** | [Model fallbacks](https://openrouter.ai/docs/guides/routing/model-fallbacks) let you specify alternatives to try when a model fails or is rate-limited. | A paid fallback produces a paid request, even if the first model was free. List only `:free` models if every attempted model must be free; fallback models can also fail. |
| **Provider selection** | [Provider routing](https://openrouter.ai/docs/guides/routing/provider-selection) can help you choose which host serves a model, rather than changing the model itself. | The Free plan does not include preferred-vendor selection. A model’s availability does not guarantee that your preferred host is available. |
| **Data-policy routing controls** | On plans that support them, filters can restrict requests to providers with suitable data policies. | The Free plan does not include data-policy-based routing. A free model name alone does not establish how the provider handles your prompts. |
| **Paid prices and platform fees** | OpenRouter’s [plan comparison](https://openrouter.ai/pricing) lists a **5.5% Standard platform fee** and **8% Business platform fee**. | The platform fee is separate from each model’s input and output token prices. Compare the total cost with calling your chosen provider directly. |
| **Usage and credit inspection** | The [key information endpoint](https://openrouter.ai/docs/api_reference/limits) reports usage and credit or budget information, helping you investigate failed calls. | A rate limit, exhausted credit balance and configured spending cap are different problems. Adding credits does not remove every limit. |

## 5. Cloudflare Workers AI: Call Models from Your Worker

If your application already runs on Cloudflare Workers, Workers AI lets you add model calls through a binding in your Worker code. You can also call its REST API from an application hosted elsewhere, so using Workers is not a requirement.

Its free allowance is measured in **Neurons**, Cloudflare’s unit for model computation. The number of requests you can make depends on the model and the work each request performs. Check your chosen model’s usage rates instead of treating the allowance as a fixed number of prompts. Details below were checked on October 22, 2026.

| Feature | Useful for | Limitation |
| --- | --- | --- |
| **Direct Worker binding** | A [Workers AI binding](https://developers.cloudflare.com/workers-ai/configuration/bindings/) lets Worker code call a model with `env.AI.run()`, keeping the integration within your existing application. | Your Worker configuration needs the binding, and you must use a supported model and its expected input format. |
| **REST access outside Workers** | The [REST API](https://developers.cloudflare.com/workers-ai/get-started/rest-api/) lets an existing backend use Workers AI without moving the application to Cloudflare. | Requires a Cloudflare account ID and an [API token for authentication](https://restfulapi.net/rest-api-authentication/). Inference still runs on Cloudflare, not on your own machine. |
| **Daily free allocation** | The [Workers AI pricing guide](https://developers.cloudflare.com/workers-ai/platform/pricing/) provides **10,000 Neurons per day**, resetting at **00:00 UTC**. | On the free plan, requests fail after the allowance is exhausted. Different models and prompt lengths consume different amounts. |
| **Paid continuation** | Workers Paid retains the daily allocation, with excess usage listed at **$0.011 per 1,000 Neurons**. | The [Workers Paid plan](https://developers.cloudflare.com/workers/platform/pricing/) starts at **$5 per month**. Include other application and storage charges when estimating the total bill. |
| **Models with paid-access requirements** | The [model catalog](https://developers.cloudflare.com/workers-ai/models/) helps you choose a model for your task and compare supported features. | Some models require Workers Paid or prepaid AI Gateway credits even when your daily free allocation is unused. The free allowance does not unlock every model. |

## 6. Ollama or LM Studio: Run Models on Your Own Computer

You can use either Ollama or LM Studio to download a model, run it on your computer and connect your application through a local API. They are independent tools; you generally need only one. Ollama suits a command-line workflow, while LM Studio provides a graphical interface for downloading models, testing prompts and starting a server.

Local inference has no hosted token bill, but it needs enough RAM or GPU memory for the model and your workload. Both products also offer cloud functionality, so check which model and features you are using if keeping data on your computer is important. Details below were checked on October 22, 2026.

| What to compare | Ollama | LM Studio |
| --- | --- | --- |
| **Best fit** | Developers who want to manage a local model service through terminal commands and configuration files. | Developers who prefer to download models, try prompts and adjust settings visually before connecting application code. |
| **Starting a local API** | The [Ollama API](https://docs.ollama.com/api/introduction) serves local models at `http://localhost:11434/api`, with an OpenAI-compatible interface at `/v1`. | Start the server from the Developer tab or use `lms server start`, as explained in the [server setup guide](https://lmstudio.ai/docs/developer/core/server). Downloading a model alone does not start the endpoint. |
| **Reusable configuration** | A [Modelfile](https://docs.ollama.com/modelfile) records the base model, system instructions and parameters so you can recreate a setup. This configures a model; it does not train one. | The graphical interface lets you adjust model and runtime settings while inspecting responses in chat. Model capabilities still determine JSON output and tool-use quality. |
| **Local data handling** | The [Ollama FAQ](https://docs.ollama.com/faq) explains how to disable cloud features with `OLLAMA_NO_CLOUD=1`, followed by a restart. This disables Ollama cloud models and web search. | [Offline operation](https://lmstudio.ai/docs/app/offline) includes chatting with downloaded models, processing documents locally and running a local server. Download the models before going offline. |
| **Memory and capacity** | The API’s `keep_alive` setting lets you keep a model loaded or unload it after a request. Longer contexts and parallel requests need more memory. | Choose a model that fits your RAM or GPU memory. A graphical interface makes management easier but cannot compensate for insufficient hardware. |
| **Local versus cloud pricing** | Ollama’s [pricing](https://ollama.com/pricing) includes free local use and optional Pro cloud access at **$20 per month**. | LM Studio’s [pricing](https://lmstudio.ai/pricing) includes **$0 local functionality** and optional Bionic+ cloud access at **$20 per month**. |
| **Main limitations** | You maintain the local service and its hardware. Local API access has no authentication by default, so restrict access or add protection before exposing it. | You manage model downloads, loading and server availability. Review network access and authentication before sharing the server with other machines. |

## 7. What Should Your Application Do When It Hits a Limit?

A free API can stop accepting requests even when your code is working correctly. An [HTTP 429 response](https://restfulapi.net/http-status-429-too-many-requests/) tells you that a rate limit was reached, but it does not identify which allowance ran out. Read the provider’s error message and headers before deciding whether to retry.

### 7.1. Decide Whether to Wait, Stop or Use a Fallback

| Situation | What your application should do |
| --- | --- |
| **A short wait is requested** | Read the [Retry-After header](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Retry-After). It can contain a delay in seconds or an HTTP date. Retry only if the wait fits within your application’s remaining time budget. |
| **No usable retry delay is provided** | For a retryable error, use increasing delays with a small random variation. Limit the attempts and total elapsed time so multiple clients do not keep retrying together. |
| **The daily allowance or credit balance is exhausted** | Stop immediate retries. Queue the task until capacity returns, ask the user to try later or use a fallback you have configured. A new API key does not necessarily provide a new allowance. |
| **The key or request is invalid** | Fix the credentials, model ID or request parameters. Repeating the same invalid request will not resolve the problem. |
| **Another provider is available** | Switch only if its data policy, features and cost are acceptable. A fallback can send the prompt to another company or turn a free request into a paid one. |
| **All attempts fail** | Return a clear message and stop. Record the provider, model, [HTTP status code](https://restfulapi.net/http-status-codes/) and retry delay for diagnosis without logging private prompts or API keys. |

For example, a chat application might allow at most three attempts within a 15-second deadline. A two-second retry delay could fit; an hour-long delay cannot. The deadline should cover request time as well as waiting. These are example settings; choose limits that suit your application.

### 7.2. Test Both Retry and Fallback Behavior Locally

The [local fallback example](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/free-llm-api-example) includes a Python client and two mock providers. You can test the decision to wait or switch without real API keys or paid calls.

1. Follow the repository README to install the dependencies and start the two mock servers on ports **8101** and **8102**.

2. Use a clean test environment with real provider keys unset. Configure the Groq and OpenRouter entries with the local URLs and test keys shown in the README.

3. Run `python free_llm.py` and inspect the output.

You should see the following sequence:

```text
gemini: skipped, GEMINI_API_KEY is not set
groq: HTTP 429 on attempt 1, retry-after 3600 s
openrouter: HTTP 429 on attempt 1, retry-after 2 s
openrouter: HTTP 200 on attempt 2, 21 tokens
answer from openrouter: HTTP 429 means the client sent too many requests.
```

The mock named `groq` asks for a one-hour wait. The example client skips it because its maximum permitted delay is ten seconds. The mock named `openrouter` asks for two seconds, then succeeds on the next attempt. These names identify local test endpoints, not calls to the real services. Restart the second mock before repeating the exercise because it returns 429 only on its first request.

The example demonstrates a basic fallback loop, not every production safeguard listed above. It permits up to three attempts per provider and handles numeric retry delays, but does not implement a single overall deadline or parse HTTP-date retry values. Add those controls, cancellation and handling for errors during streaming before adapting it for production. A long retry delay alone also does not prove that a daily quota is exhausted.

## 8. Conclusion

Start with the task you need the model to perform. Gemini combines model access with built-in tools; Groq focuses on fast generation; OpenRouter helps you compare providers; and Workers AI fits applications already using Cloudflare. Ollama and LM Studio give you local options, with different ways to manage models and run an API server.

Pick one or two options and test them with examples from your application. Compare answer quality, usage limits and data handling, then check what happens when a request fails. The right free API is one that handles your task well and has limits you can work with.

Happy Learning!
