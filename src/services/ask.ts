import type { RequestContext } from '@mastra/core/request-context';
import { z } from 'zod';
import {
  buildSopCopilotPrompt,
  buildSopCopilotRequestContext,
  SopAnswerSchema,
  sopCopilotAgent,
  type SopAnswerOutput,
  type SopCopilotRequestContext,
} from '../mastra/agents/sop-copilot';
import {
  assertSafeOutboundUrl,
  createSafeOutboundFetch,
  SsrfBlockedError,
  type OutboundUrlPolicy,
} from '../security/ssrf-guard';
import { UpstreamAiError } from './embedding';

export const DEFAULT_SAFE_FALLBACK_MESSAGE =
  'I could not find any information about that in the SOP documents you are authorized to access. Please confirm directly with your division manager or PIC.';

export const AskRequestSchema = z.object({
  llm_config: z.object({
    base_url: z.string().trim().min(1, 'llm_config.base_url is required'),
    api_key: z.string().trim().min(1, 'llm_config.api_key is required'),
    model_name: z.string().trim().min(1, 'llm_config.model_name is required').max(150),
    temperature: z.number().min(0).max(2).optional().default(0.1),
    max_tokens: z.number().int().min(64).max(16384).optional().default(1024),
  }),
  question: z.string().trim().min(1, 'question is required').max(2000),
  chunks: z
    .array(
      z.object({
        chunk_id: z.string().trim().min(1),
        document_title: z.string().trim().min(1),
        version: z.string().trim().default(''),
        location: z.string().trim().default('Document'),
        content: z.string().trim().min(1),
      }),
    )
    .max(25),
});

export type AskRequestPayload = z.infer<typeof AskRequestSchema>;

export interface AskAgentExecutor {
  generateAnswer(params: {
    prompt: string;
    requestContext: RequestContext<SopCopilotRequestContext>;
    temperature: number;
    maxTokens: number;
    abortSignal?: AbortSignal;
  }): Promise<SopAnswerOutput>;
}

export interface AskServiceOptions {
  urlPolicy: OutboundUrlPolicy;
  agentExecutor?: AskAgentExecutor;
}

export const defaultMastraAgentExecutor: AskAgentExecutor = {
  async generateAnswer({ prompt, requestContext, temperature, maxTokens, abortSignal }) {
    const result = await sopCopilotAgent.generate(prompt, {
      requestContext,
      structuredOutput: {
        schema: SopAnswerSchema,
        jsonPromptInjection: 'auto',
      },
      modelSettings: {
        temperature,
        maxOutputTokens: maxTokens,
      },
      abortSignal,
    });
    return result.object;
  },
};

export function sanitizeAskAnswer(
  raw: SopAnswerOutput,
  allowedChunkIds: Set<string>,
): SopAnswerOutput {
  if (!raw.is_grounded) {
    return {
      is_grounded: false,
      answer: raw.answer.trim() || DEFAULT_SAFE_FALLBACK_MESSAGE,
      citations: [],
    };
  }

  const seen = new Set<string>();
  const validCitations: SopAnswerOutput['citations'] = [];

  for (const citation of raw.citations ?? []) {
    const id = citation.chunk_id.trim();
    if (!id || !allowedChunkIds.has(id) || seen.has(id)) {
      continue;
    }
    seen.add(id);
    validCitations.push({
      chunk_id: id,
      quote: citation.quote.trim(),
    });
  }

  const cleanAnswer = raw.answer.trim();
  if (!cleanAnswer || validCitations.length === 0) {
    return {
      is_grounded: false,
      answer: DEFAULT_SAFE_FALLBACK_MESSAGE,
      citations: [],
    };
  }

  return {
    is_grounded: true,
    answer: cleanAnswer,
    citations: validCitations,
  };
}

export class CopilotAskService {
  private readonly urlPolicy: OutboundUrlPolicy;
  private readonly agentExecutor: AskAgentExecutor;

  constructor(options: AskServiceOptions) {
    this.urlPolicy = options.urlPolicy;
    this.agentExecutor = options.agentExecutor ?? defaultMastraAgentExecutor;
  }

  async ask(payload: AskRequestPayload, abortSignal?: AbortSignal): Promise<SopAnswerOutput> {
    const safeUrl = await assertSafeOutboundUrl(payload.llm_config.base_url, this.urlPolicy, {
      forbidQueryAndHash: true,
    });

    if (payload.chunks.length === 0) {
      return {
        is_grounded: false,
        answer: DEFAULT_SAFE_FALLBACK_MESSAGE,
        citations: [],
      };
    }

    const prompt = buildSopCopilotPrompt(payload.question, payload.chunks);
    const safeFetch = createSafeOutboundFetch(this.urlPolicy);
    const requestContext = buildSopCopilotRequestContext({
      baseUrl: safeUrl.toString().replace(/\/+$/, ''),
      apiKey: payload.llm_config.api_key,
      modelName: payload.llm_config.model_name,
      fetchFn: safeFetch,
    });

    let rawOutput: SopAnswerOutput;
    try {
      rawOutput = await this.agentExecutor.generateAnswer({
        prompt,
        requestContext,
        temperature: payload.llm_config.temperature,
        maxTokens: payload.llm_config.max_tokens,
        abortSignal,
      });
    } catch (err) {
      if (abortSignal?.aborted || err instanceof SsrfBlockedError) {
        throw err;
      }
      throw new UpstreamAiError(
        `Copilot LLM call failed: ${err instanceof Error ? err.message : 'unexpected provider error'}`,
      );
    }

    const allowedIds = new Set(payload.chunks.map((c) => c.chunk_id));
    return sanitizeAskAnswer(rawOutput, allowedIds);
  }
}
