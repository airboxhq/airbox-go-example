# Airbox Go example

Send WhatsApp and Instagram messages with [Airbox](https://airboxhq.dev) from Go: one REST API for both. The example sends on WhatsApp. To send on Instagram, set `channel` to `instagram` and `to` to the `from` of the customer's message.

## Run it

1. Get a test key: sign up at [app.airboxhq.dev/signup](https://app.airboxhq.dev/signup). A test key sends to a simulator, so nothing reaches a real phone.
2. Put it in the environment:

   ```bash
   export AIRBOX_API_KEY=your-test-key
   ```

3. Fetch the SDK and run:

   ```bash
   go mod tidy
   go run .
   ```

## Docs

The [docs](https://airboxhq.dev/docs) cover every call, and [llms-full.txt](https://airboxhq.dev/llms-full.txt) gives a coding agent the whole API in one file.

- [Quickstart](https://airboxhq.dev/docs/quickstart) and [test mode](https://airboxhq.dev/docs/test-mode).
- [The Go SDK's page](https://airboxhq.dev/docs/sdks/go): every call with its endpoint.
- [Webhooks](https://airboxhq.dev/docs/webhooks): events, signatures and retries.
- [Connecting a client](https://airboxhq.dev/docs/connecting).

## License

MIT
