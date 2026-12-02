// Guard test for the custom (fork) realtime endpoint format.
//
// The realtime relay adds the 'openai/realtime' entry to configurableChannelEndpointApiFormats
// in the upstream-owned schema.ts. Removing it still type-checks, so this test fails loudly when
// an upstream merge drops it. It also pins the locale labels that live in the custom
// realtime.json files. The per-second billing lines are guarded in duration-price-item.test.mjs.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import test from 'node:test';

const srcRoot = join(import.meta.dirname, '..', '..');

function read(relativePath) {
  return readFileSync(join(srcRoot, relativePath), 'utf8');
}

test('the endpoints dialog offers openai/realtime (fork hook in schema.ts)', () => {
  const schema = read('features/channels/data/schema.ts');
  assert.match(
    schema,
    /configurableChannelEndpointApiFormats[^;]*'openai\/realtime'/,
    "configurableChannelEndpointApiFormats must contain 'openai/realtime' (fork hook)"
  );
});

test('both locales label the openai/realtime format', () => {
  for (const locale of ['en', 'zh-CN']) {
    const catalog = JSON.parse(read(join('locales', locale, 'realtime.json')));
    assert.ok(
      catalog['channels.dialogs.fields.apiFormat.formats.openai/realtime'],
      `${locale} is missing the openai/realtime format label`
    );
  }
});

test('isRealtimeProtocol only treats the upstream websocket protocols as channel-owned', async () => {
  const { isRealtimeProtocol } = await import('../channels/data/channel-realtime.ts');
  // fork: the custom relay endpoint stays an ordinary endpoint
  if (isRealtimeProtocol('openai/realtime-ws') !== true) throw new Error('openai/realtime-ws should be a protocol');
  if (isRealtimeProtocol('qwen/realtime-ws') !== true) throw new Error('qwen/realtime-ws should be a protocol');
  if (isRealtimeProtocol('openai/realtime') !== false) throw new Error('openai/realtime should not be a protocol');
});

test('does not flag a custom openai/realtime endpoint as legacy realtime', async () => {
  const { hasLegacyRealtimeEndpoints } = await import('../channels/data/channel-realtime.ts');
  if (hasLegacyRealtimeEndpoints([{ apiFormat: 'openai/realtime' }]) !== false) {
    throw new Error('custom openai/realtime endpoint must not be flagged as legacy');
  }
  if (hasLegacyRealtimeEndpoints([{ apiFormat: 'openai/realtime-ws' }]) !== true) {
    throw new Error('openai/realtime-ws should be flagged as legacy endpoint use');
  }
});

test('getConfigurableApiFormatsForChannelType still offers openai/realtime', async () => {
  const { getConfigurableApiFormatsForChannelType } = await import('../channels/data/protocol-options.ts');
  const { loadChannelSchema } = await import('../channels/data/load-channel-schema.mjs');
  const { configurableChannelEndpointApiFormats } = await loadChannelSchema();
  const formats = getConfigurableApiFormatsForChannelType('openai', configurableChannelEndpointApiFormats);
  if (!formats.includes('openai/realtime')) throw new Error('openai/realtime missing from configurable formats');
  if (formats.includes('openai/realtime-ws')) throw new Error('openai/realtime-ws should not be in endpoint format list');
});
