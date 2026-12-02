import { z } from 'zod';
import { pageInfoSchema } from '@/gql/pagination';
import { vertexServiceAccountCredentialSchema, vertexServiceAccountShapeSchema } from './vertex-service-account';

export const apiFormatSchema = z.enum([
  'openai/chat_completions',
  'openai/responses',
  'openai/responses-ws',
  'openai/realtime',
  'openai/realtime-ws',
  'openai/image_generation',
  'openai/image_edit',
  'openai/image_variation',
  'openai/embeddings',
  'openai/video',
  'zenmux/video',
  'openai/moderations',
  'openai/alpha_search',
  'openai/decisions',
  'openai/audio_speech',
  'openai/audio_transcriptions',
  'openai/audio_translations',
  'anthropic/messages',
  'gemini/contents',
  'gemini/embeddings',
  'aisdk/text',
  'aisdk/datastream',
  'jina/rerank',
  'jina/embeddings',
  'typesafe/systemone',
  'ollama/chat',
  'qwen/realtime-ws',
]);

export type ApiFormat = z.infer<typeof apiFormatSchema>;

export const configurableChannelEndpointApiFormats = [
  'openai/chat_completions',
  'openai/responses',
  'openai/image_generation',
  'openai/image_edit',
  'openai/image_variation',
  'openai/embeddings',
  'zenmux/video',
  'openai/moderations',
  'openai/alpha_search',
  'openai/decisions',
  'openai/audio_speech',
  'openai/audio_transcriptions',
  'openai/audio_translations',
  'anthropic/messages',
  'gemini/contents',
  'gemini/embeddings',
  'jina/rerank',
  'jina/embeddings',
  'typesafe/systemone',
  'openai/realtime', // fork: realtime relay endpoint, see docs/en/api-reference/realtime.md
] as const;

export const configurableChannelEndpointApiFormatSchema = z.enum(configurableChannelEndpointApiFormats);

// Channel Endpoint
export const channelEndpointSchema = z.object({
  handshakeTimeoutMs: z.number().int().min(1000).max(60000).optional().nullable(),
  apiFormat: z.string().min(1),
  path: z.string().optional(),
  baseURL: z.url('Invalid URL').optional().or(z.literal('')),
  transport: z.enum(['http', 'websocket']).optional().or(z.literal('')),
});
export type ChannelEndpoint = z.infer<typeof channelEndpointSchema>;

// Channel endpoint auto-detection result
export const detectedChannelEndpointSchema = z.object({
  apiFormat: z.string().min(1),
  supported: z.boolean(),
  statusCode: z.number().int().optional().nullable(),
  reason: z.string(),
});
export type DetectedChannelEndpoint = z.infer<typeof detectedChannelEndpointSchema>;

// Channel Types
export const channelTypeSchema = z.enum([
  'openai',
  'openai_responses',
  'atlascloud',
  'qiniu',
  'qiniu_anthropic',
  'fenno',
  'cline',
  'codex',
  'anthropic',
  'anthropic_aws',
  'anthropic_gcp',
  'gemini_openai',
  'gemini',
  'gemini_vertex',
  'deepseek',
  'deepseek_anthropic',
  'deepinfra',
  'doubao',
  'doubao_anthropic',
  'moonshot',
  'moonshot_anthropic',
  'zhipu',
  'zai',
  'zhipu_anthropic',
  'zai_anthropic',
  'vercel',
  'anthropic_fake',
  'openai_fake',
  'openrouter',
  'xiaomi',
  'xiaomi_anthropic',
  'xai',
  'xai_responses',
  'xai_subscription',
  'ppio',
  'siliconflow',
  'volcengine',
  'volcengine_anthropic',
  'longcat',
  'longcat_anthropic',
  'minimax',
  'minimax_anthropic',
  'aihubmix',
  'aihubmix_anthropic',
  'burncloud',
  'modelscope',
  'bailian',
  'bailian_responses',
  'bailian_anthropic',
  'moonshot_coding',
  'jina',
  'typesafe',
  'cloudflare',
  'github',
  'github_copilot',
  'claudecode',
  'antigravity',
  'cerebras',
  'nanogpt',
  'nanogpt_responses',
  'fireworks',
  'opencode_go',
  'opencode_go_anthropic',
  'ollama',
  'ollama_anthropic',
  'evolink',
  'evolink_anthropic',
  'groq',
  'zenmux',
  'zenmux_responses',
  'zenmux_anthropic',
  'zenmux_gemini',
  'zenmux_video',
  'commandcode',
  'commandcode_anthropic',
]);
export type ChannelType = z.infer<typeof channelTypeSchema>;

// Channel Status
export const channelStatusSchema = z.enum(['enabled', 'disabled', 'archived']);
export type ChannelStatus = z.infer<typeof channelStatusSchema>;

export const capabilityPolicySchema = z.enum(['unlimited', 'require', 'forbid']);
export type CapabilityPolicy = z.infer<typeof capabilityPolicySchema>;

export const apiKeyAutoDisableActionSchema = z.enum([
  'temporary_disable',
  'disable_until_cron',
  'permanent_disable',
  'permanent_disable_delete',
]);
export type APIKeyAutoDisableAction = z.infer<typeof apiKeyAutoDisableActionSchema>;

export const apiKeyAutoDisableModeSchema = z.enum(['inherit', 'custom', 'off']);
export type APIKeyAutoDisableMode = z.infer<typeof apiKeyAutoDisableModeSchema>;

/** GraphQL may still emit "" for unset mode; treat it as null before enum checks. */
export function coerceApiKeyAutoDisableMode(value: unknown): unknown {
  return value === '' ? null : value;
}

export const apiKeyAutoDisableRuleSchema = z.object({
  statusCodes: z.array(z.number().int().min(100).max(599)).optional().nullable(),
  keywordPatterns: z.array(z.string()).optional().nullable(),
  times: z.number().int().min(1),
  action: apiKeyAutoDisableActionSchema,
  disableDurationMinutes: z.number().int().positive().optional().nullable(),
  disableUntilCron: z.string().optional().nullable(),
  disableUntilTimezone: z.string().optional().nullable(),
});
export type APIKeyAutoDisableRule = z.infer<typeof apiKeyAutoDisableRuleSchema>;

export const apiKeyAutoDisableRuleFormSchema = apiKeyAutoDisableRuleSchema
  .refine((rule) => (rule.statusCodes?.length ?? 0) > 0 || (rule.keywordPatterns?.some((pattern) => pattern.trim() !== '') ?? false), {
    message: 'At least one status code or keyword pattern is required',
    path: ['statusCodes'],
  })
  .refine((rule) => rule.action !== 'temporary_disable' || (rule.disableDurationMinutes ?? 0) > 0, {
    message: 'Temporary disable requires a duration',
    path: ['disableDurationMinutes'],
  })
  .refine((rule) => rule.action !== 'disable_until_cron' || (rule.disableUntilCron ?? '').trim() !== '', {
    message: 'Scheduled recovery requires a cron expression',
    path: ['disableUntilCron'],
  });

export const channelScheduledDisableSchema = z.object({
  disableCron: z.string(),
  disableTimezone: z.string().nullable().optional(),
  reenableMode: z.string().nullable().optional(),
  reenableCron: z.string().nullable().optional(),
  reenableTimezone: z.string().nullable().optional(),
});
export type ChannelScheduledDisable = z.infer<typeof channelScheduledDisableSchema>;

export const channelPoliciesSchema = z.object({
  stream: capabilityPolicySchema.optional(),
  apiKeyAutoDisableMode: z.preprocess(coerceApiKeyAutoDisableMode, apiKeyAutoDisableModeSchema.optional().nullable()),
  apiKeyAutoDisableRules: z.array(apiKeyAutoDisableRuleSchema).optional().nullable(),
  scheduledDisable: channelScheduledDisableSchema.optional().nullable(),
});
export type ChannelPolicies = z.infer<typeof channelPoliciesSchema>;

// Model Mapping
export const modelMappingSchema = z.object({
  from: z.string(),
  to: z.string(),
});
export type ModelMapping = z.infer<typeof modelMappingSchema>;

// Header Entry
export const headerEntrySchema = z.object({
  key: z.string().min(1, 'Header key is required'),
  value: z.string(),
});
export type HeaderEntry = z.infer<typeof headerEntrySchema>;

// Override Operation
export const overrideMatchSchema = z.object({
  path: z.string().trim().min(1),
  eq: z.string().trim().min(1),
});
export type OverrideMatch = z.infer<typeof overrideMatchSchema>;

export const overrideOperationSchema = z.object({
  op: z.enum(['set', 'set_if_absent', 'delete', 'rename', 'copy', 'array_append', 'array_prepend', 'array_insert', 'array_remove']),
  path: z.string().optional(),
  from: z.string().optional(),
  to: z.string().optional(),
  value: z.any().optional(),
  condition: z.string().optional(),
  match: overrideMatchSchema.nullish(),
  index: z.number().int().nullish(),
  splat: z.boolean().nullish(),
});
export type OverrideOperation = z.infer<typeof overrideOperationSchema>;

// Proxy Type
export const proxyTypeSchema = z.enum(['disabled', 'environment', 'url']);
export type ProxyType = z.infer<typeof proxyTypeSchema>;

// Proxy Config
export const proxyConfigSchema = z.object({
  type: proxyTypeSchema,
  url: z.string().optional(),
  username: z.string().optional(),
  password: z.string().optional(),
  disableConnectionReuse: z.boolean().optional(),
});
export type ProxyConfig = z.infer<typeof proxyConfigSchema>;

// Transform Options
export const reasoningEffortMappingSchema = z.object({
  from: z.string().min(1),
  to: z.string().min(1),
});
export type ReasoningEffortMapping = z.infer<typeof reasoningEffortMappingSchema>;

export const transformOptionsSchema = z.object({
  forceArrayInstructions: z.boolean().optional(),
  forceArrayInputs: z.boolean().optional(),
  forceArrayStop: z.boolean().optional(),
  replaceDeveloperRoleWithSystem: z.boolean().optional(),
  reasoningEffortMapping: z.array(reasoningEffortMappingSchema).nullish(),
});
export type TransformOptions = z.infer<typeof transformOptionsSchema>;

// Channel Probe
export const channelProbePointSchema = z.object({
  timestamp: z.number(),
  totalRequestCount: z.number(),
  successRequestCount: z.number(),
  avgTokensPerSecond: z.number().optional().nullable(),
  avgTimeToFirstTokenMs: z.number().optional().nullable(),
});
export type ChannelProbePoint = z.infer<typeof channelProbePointSchema>;

export const channelProbeDataSchema = z.object({
  channelID: z.string(),
  points: z.array(channelProbePointSchema),
});
export type ChannelProbeData = z.infer<typeof channelProbeDataSchema>;

// Channel Rate Limit
export const channelRateLimitSchema = z.object({
  rpm: z.number().int().nonnegative().optional().nullable(),
  tpm: z.number().int().nonnegative().optional().nullable(),
  maxConcurrent: z.number().int().nonnegative().optional().nullable(),
  queueSize: z.number().int().nonnegative().optional().nullable(),
  queueTimeoutMs: z.number().int().nonnegative().optional().nullable(),
});
export type ChannelRateLimit = z.infer<typeof channelRateLimitSchema>;

// Channel quota
export const channelQuotaPeriodTypeSchema = z.enum(['all_time', 'past_duration', 'calendar_duration']);
export type ChannelQuotaPeriodType = z.infer<typeof channelQuotaPeriodTypeSchema>;

export const channelQuotaPastDurationUnitSchema = z.enum(['minute', 'hour', 'day']);
export type ChannelQuotaPastDurationUnit = z.infer<typeof channelQuotaPastDurationUnitSchema>;

export const channelQuotaCalendarDurationUnitSchema = z.enum(['day', 'month']);
export type ChannelQuotaCalendarDurationUnit = z.infer<typeof channelQuotaCalendarDurationUnitSchema>;

export const channelQuotaPeriodSchema = z.object({
  type: channelQuotaPeriodTypeSchema,
  pastDuration: z.object({ value: z.number().int().positive(), unit: channelQuotaPastDurationUnitSchema }).optional().nullable(),
  calendarDuration: z.object({ unit: channelQuotaCalendarDurationUnitSchema }).optional().nullable(),
});
export type ChannelQuotaPeriod = z.infer<typeof channelQuotaPeriodSchema>;

export const channelQuotaSchema = z.object({
  requests: z.number().int().positive().optional().nullable(),
  totalTokens: z.number().int().positive().optional().nullable(),
  cost: z.coerce.number().nonnegative().optional().nullable(),
  period: channelQuotaPeriodSchema,
});
export type ChannelQuota = z.infer<typeof channelQuotaSchema>;

export const channelQuotaWindowSchema = z.object({
  start: z.coerce.date().optional().nullable(),
  end: z.coerce.date().optional().nullable(),
});
export type ChannelQuotaWindow = z.infer<typeof channelQuotaWindowSchema>;

export const channelQuotaUsageValueSchema = z.object({
  requestCount: z.number(),
  totalTokens: z.number(),
  totalCost: z.coerce.number(),
});
export type ChannelQuotaUsageValue = z.infer<typeof channelQuotaUsageValueSchema>;

export const channelQuotaUsageSchema = z.object({
  channelID: z.string(),
  quota: channelQuotaSchema,
  window: channelQuotaWindowSchema,
  usage: channelQuotaUsageValueSchema,
});
export type ChannelQuotaUsage = z.infer<typeof channelQuotaUsageSchema>;

// Live snapshot of the per-channel concurrency limiter.
// Returned from the backend only when MaxConcurrent is configured.
export const channelLimiterStatsSchema = z.object({
  inFlight: z.number().int().nonnegative(),
  waiting: z.number().int().nonnegative(),
  capacity: z.number().int().nonnegative(),
  queueSize: z.number().int().nonnegative(),
});
export type ChannelLimiterStats = z.infer<typeof channelLimiterStatsSchema>;

export const retryableErrorPatternSchema = z.object({
  pattern: z.string().min(1),
  regex: z.boolean().optional().nullable(),
});
export type RetryableErrorPattern = z.infer<typeof retryableErrorPatternSchema>;

// Per-model outbound protocol override: forces the api formats a model may use.
// Every listed api_format must already be configured as a channel endpoint.
export const modelProtocolSchema = z.object({
  model: z.string().min(1),
  apiFormats: z.array(z.string().min(1)).min(1),
  // Older channels do not persist this flag; those overrides remain active.
  enabled: z
    .boolean()
    .nullish()
    .transform((value) => value ?? true),
});
export type ModelProtocol = z.infer<typeof modelProtocolSchema>;

// Provider quota collection settings stored inside channel settings. Mirrors the
// GraphQL `CommandCodeQuotaSettings` / `ChannelProviderQuotaSettings` types; it
// is used for the Command Code billing-quota cookie, kept separate from API
// credentials.
export const commandCodeQuotaSettingsSchema = z.object({
  authCookie: z.string().optional().nullable(),
});
export type CommandCodeQuotaSettings = z.infer<typeof commandCodeQuotaSettingsSchema>;

export const ollamaQuotaSettingsSchema = z.object({
  authCookie: z.string().optional().nullable(),
});
export type OllamaQuotaSettings = z.infer<typeof ollamaQuotaSettingsSchema>;

export const channelProviderQuotaSettingsSchema = z.object({
  commandCode: commandCodeQuotaSettingsSchema.optional().nullable(),
  ollama: ollamaQuotaSettingsSchema.optional().nullable(),
});
export type ChannelProviderQuotaSettings = z.infer<typeof channelProviderQuotaSettingsSchema>;

export const channelHealthProbeSettingsSchema = z.object({
  probeEnabled: z.boolean().optional().nullable(),
});
export type ChannelHealthProbeSettings = z.infer<typeof channelHealthProbeSettingsSchema>;

// Per-channel overrides for the global retry policy response timeouts. A null
// object (or INHERIT mode) follows the global settings; CUSTOM overrides the
// corresponding value when set and inherits it when null.
//
// The upper bound is deliberately not enforced here: the backend rejects an
// out-of-range override on save, and a parse that also rejected it would break
// the whole channel list when the two bounds drift apart.
export const channelResponseTimeoutSchema = z.object({
  mode: z.enum(['INHERIT', 'CUSTOM']).optional().nullable(),
  streamFirstEventTimeoutSeconds: z.number().int().min(0).optional().nullable(),
  nonStreamResponseTimeoutSeconds: z.number().int().min(0).optional().nullable(),
});
export type ChannelResponseTimeout = z.infer<typeof channelResponseTimeoutSchema>;

// Channel Settings
export const channelRealtimeSchema = z.union([z.object({
  enabled: z.boolean(),
  protocol: z.enum(['openai/realtime-ws', 'qwen/realtime-ws']),
  baseURL: z.string(),
  path: z.string(),
  handshakeTimeoutMs: z.number().int().min(1000).max(60000).optional().nullable(),
  clientEventsPerSecond: z.number().int().min(256).max(4096).optional().nullable(),
}), z.object({ enabled: z.literal(false), protocol: z.literal(''), baseURL: z.literal(''), path: z.literal(''), handshakeTimeoutMs: z.null().optional(), clientEventsPerSecond: z.number().int().min(256).max(4096).optional().nullable() })]);
export type ChannelRealtime = z.infer<typeof channelRealtimeSchema>;

export const channelSettingsSchema = z.object({
  realtime: channelRealtimeSchema.optional().nullable(),
  extraModelPrefix: z.string().optional(),
  modelMappings: z.array(modelMappingSchema).optional().nullable(),
  autoTrimedModelPrefixes: z.array(z.string()).optional().nullable(),
  hideOriginalModels: z.boolean().optional(),
  hideMappedModels: z.boolean().optional(),
  lowercaseModelId: z.boolean().optional(),
  syncModelPrices: z.boolean().optional(),
  bodyOverrideOperations: z.array(overrideOperationSchema).optional(),
  headerOverrideOperations: z.array(overrideOperationSchema).optional(),
  proxy: proxyConfigSchema.optional().nullable(),
  transformOptions: transformOptionsSchema.optional(),
  passThroughUserAgent: z.boolean().optional().nullable(),
  preferResponsesWebSocket: z.boolean().optional().nullable(),
  passThroughBody: z.boolean().optional().nullable(),
  rateLimit: channelRateLimitSchema.optional().nullable(),
  quota: channelQuotaSchema.optional().nullable(),
  quotaTimezone: z.string().optional().nullable(),
  healthProbe: channelHealthProbeSettingsSchema.optional().nullable(),
  retryableStatusCodes: z.array(z.number().int().min(400).max(599)).optional().nullable(),
  retryableErrorPatterns: z.array(retryableErrorPatternSchema).optional().nullable(),
  // The server persists this as a plain int and does not clamp it, so reads must
  // tolerate any value an API client could have stored; the editor still bounds
  // user input. A strict upper bound here can reject a whole channel response.
  maxSingleChannelRetries: z.number().int().min(0).optional().nullable(),

  responseTimeout: channelResponseTimeoutSchema.optional().nullable(),
  modelProtocols: z.array(modelProtocolSchema).optional().nullable(),
  providerQuota: channelProviderQuotaSettingsSchema.optional().nullable(),
  // The backend stores an empty strategy for "unset" and returns it verbatim, and
  // an API client may store any string. Normalize every unrecognized value to the
  // default instead of rejecting it, so such a channel still loads and the
  // inferred type stays the narrow strategy union the editor expects.
  apiKeyStrategy: z
    .enum(['sticky', 'random', 'round_robin', 'round_robin_success', 'priority', 'fixed'])
    .catch('sticky')
    .nullable()
    .optional(),
  apiKeyRoundRobinSwitchAfter: z.number().int().min(0).max(2147483647).optional().nullable(),
  quotaRoutingMode: z.enum(['INHERIT', 'IGNORE_QUOTA', 'REMOVE_ON_EXHAUSTED', 'BACKPRESSURE']).optional(),
});

export type ChannelSettings = z.infer<typeof channelSettingsSchema>;
export type ChannelQuotaRoutingMode = NonNullable<ChannelSettings['quotaRoutingMode']>;

// Channel Model Entry
export const channelModelEntrySchema = z.object({
  requestModel: z.string(),
  actualModel: z.string(),
  source: z.string(),
});
export type ChannelModelEntry = z.infer<typeof channelModelEntrySchema>;

// Channel Credentials
export const channelCredentialsSchema = z.object({
  isOAuth: z.boolean().optional(),
  apiKey: z.string().optional().nullable(),
  apiKeys: z.array(z.string()).optional().nullable(),
  // Read-side shape only: persisted credentials are echoed for the form and may
  // predate the triple, so this schema must not reject stored data. Strict
  // validation lives on the write schemas below.
  vertexApiKeys: z
    .array(
      z.object({
        projectID: z.string(),
        apiKey: z.string(),
        region: z.string(),
      })
    )
    .optional()
    .nullable(),
  // Service account credentials share the channel with the API key rows. credentialRef
  // is issued by the backend and is read-only: it identifies a row for disable/test
  // without exposing the JSON body.
  vertexServiceAccounts: z
    .array(
      z.object({
        projectID: z.string(),
        region: z.string(),
        jsonData: z.string(),
        credentialRef: z.string().optional().nullable(),
      })
    )
    .optional()
    .nullable(),
  // Optional provider management/console API key (e.g. ZenMux) used only for
  // server-side quota checks; inference keeps using apiKey/apiKeys.
  managementApiKey: z.string().optional().nullable(),
  oauth: z
    .object({
      accessToken: z.string().optional().nullable(),
      refreshToken: z.string().optional().nullable(),
      clientID: z.string().optional().nullable(),
      accountID: z.string().optional().nullable(),
      expiresAt: z.string().optional().nullable(),
      tokenType: z.string().optional().nullable(),
      scopes: z.array(z.string()).optional().nullable(),
    })
    .optional()
    .nullable(),
  gcp: z
    .object({
      region: z.string(),
      projectID: z.string(),
      jsonData: z.string(),
    })
    .optional()
    .nullable(),
});
export type ChannelCredentials = z.infer<typeof channelCredentialsSchema>;

export const providerQuotaStatusSchema = z.object({
  status: z.enum(['available', 'warning', 'exhausted', 'unknown']),
  nextResetAt: z.string().optional().nullable(),
  ready: z.boolean(),
  quotaData: z.record(z.string(), z.unknown()),
  providerType: z.string(),
  accountKey: z.string().optional().nullable(),
});
export type ProviderQuotaStatus = z.infer<typeof providerQuotaStatusSchema>;

// Disabled API Key
export const disabledAPIKeySchema = z.object({
  key: z.string(),
  disabledAt: z.string(),
  errorCode: z.number(),
  reason: z.string().optional().nullable(),
  expiresAt: z.string().optional().nullable(),
  // True when a proactive provider quota observation owns the disable. Missing
  // means a manual, plugin or HTTP-rule disable (every pre-upgrade record).
  quotaDisabled: z.boolean().optional().default(false),
});
export type DisabledAPIKey = z.infer<typeof disabledAPIKeySchema>;

// Sentinel the backend uses to identify a channel's OAuth credential in the
// disable bookkeeping (see objects.OAuthCredentialRef). It is not a real key,
// so it must be labelled rather than masked, and it cannot be deleted.
export const OAUTH_CREDENTIAL_REF = '__oauth__';

// Channel
export const channelSchema = z.object({
  id: z.string(),
  createdAt: z.string(),
  updatedAt: z.string(),
  type: channelTypeSchema,
  baseURL: z.string(),
  name: z.string(),
  status: channelStatusSchema,
  policies: channelPoliciesSchema.optional().nullable(),
  credentials: channelCredentialsSchema.optional().nullable(),
  providerQuotaStatus: providerQuotaStatusSchema.optional().nullable(),
  disabledAPIKeys: z.array(disabledAPIKeySchema).optional().nullable(),
  supportedModels: z.array(z.string()).default([]),
  autoSyncSupportedModels: z.boolean().default(false),
  autoSyncModelPattern: z.string().optional().default(''),
  manualModels: z.array(z.string()).optional().default([]).nullable(),
  tags: z.array(z.string()).optional().default([]).nullable(),
  defaultTestModel: z.string(),
  settings: channelSettingsSchema.optional().nullable(),
  orderingWeight: z.number().optional().default(0),
  priority: z.number().optional().default(0),
  errorMessage: z.string().optional().nullable(),
  remark: z.string().optional().nullable(),
  allModelEntries: z.array(channelModelEntrySchema).optional(),
  liveLimiterStats: channelLimiterStatsSchema.optional().nullable(),
  endpoints: z.array(channelEndpointSchema).optional().default([]).nullable(),
  defaultEndpoints: z.array(channelEndpointSchema).optional().default([]).nullable(),
});
export type Channel = z.infer<typeof channelSchema>;

// Simplified schema for saveChannelEndpoints mutation response
export const channelEndpointsResponseSchema = z.object({
  id: z.string(),
  type: channelTypeSchema,
  name: z.string(),
  defaultEndpoints: z.array(channelEndpointSchema).optional().default([]).nullable(),
  endpoints: z.array(channelEndpointSchema).optional().default([]).nullable(),
});
export type ChannelEndpointsResponse = z.infer<typeof channelEndpointsResponseSchema>;

export const testAPIKeyResultSchema = z.object({
  keyPrefix: z.string(),
  success: z.boolean(),
  latency: z.number(),
  ttfbMs: z.number().optional().nullable(),
  ttftMs: z.number().optional().nullable(),
  totalMs: z.number().optional().default(0),
  stream: z.boolean().optional().default(false),
  error: z.string().optional().nullable(),
  disabled: z.boolean(),
});
export type TestAPIKeyResult = z.infer<typeof testAPIKeyResultSchema>;

export const testChannelAPIKeysPayloadSchema = z.object({
  channelID: z.string(),
  total: z.number(),
  successCount: z.number(),
  failedCount: z.number(),
  results: z.array(testAPIKeyResultSchema),
});
export type TestChannelAPIKeysPayload = z.infer<typeof testChannelAPIKeysPayloadSchema>;

const optionalIntInputSchema = z.preprocess((value) => {
  if (value === null || typeof value === 'undefined') {
    return undefined;
  }

  if (typeof value === 'string') {
    const trimmed = value.trim();
    if (trimmed === '') {
      return undefined;
    }

    if (/^[+-]?\d+$/.test(trimmed)) {
      return Number(trimmed);
    }
  }

  return value;
}, z.number().int().optional());

// Pricing Schemas
export const pricingModeSchema = z.enum(['flat_fee', 'usage_per_unit', 'usage_tiered', 'usage_volume']);
export type PricingMode = z.infer<typeof pricingModeSchema>;

// custom: realtime per-second billing (duration_seconds), see CUSTOM_BRANCH_RULES.md section 5.
export const priceItemCodeSchema = z.enum([
  'prompt_tokens',
  'completion_tokens',
  'prompt_cached_tokens',
  'prompt_write_cached_tokens',
  'realtime_input_text_tokens',
  'realtime_input_audio_tokens',
  'realtime_output_text_tokens',
  'realtime_output_audio_tokens',
  'realtime_input_image_tokens',
  'realtime_cached_input_text_tokens',
  'realtime_cached_input_audio_tokens',
  'realtime_translation_audio_samples',
  'realtime_cached_input_image_tokens',,
  'duration_seconds',
]);
