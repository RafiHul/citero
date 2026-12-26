import { createOpenAICompatible } from '@ai-sdk/openai-compatible';
import { Agent } from '@mastra/core/agent';
import { RequestContext } from '@mastra/core/request-context';
import { z } from 'zod';
import { createSafeOutboundFetch } from '../../security/ssrf-guard';

export interface AskContextChunk {
  chunk_id: string;
  document_title: string;
  version: string;
  location: string;
  content: string;
}

export interface SopCopilotRuntimeConfig {
  baseUrl: string;
  apiKey: string;
  modelName: string;
  fetchFn?: typeof fetch;
}

export type SopCopilotRequestContext = {
  llmConfig: SopCopilotRuntimeConfig;
};

export const SopAnswerSchema = z.object({
  is_grounded: z
    .boolean()
    .describe(
      'true if the answer is fully supported by [CONTEXT]; false if information is missing or insufficient.',
    ),
  answer: z
    .string()
    .describe(
      'Concise, structured answer based strictly on [CONTEXT], or an honest refusal message if is_grounded is false.',
    ),
  citations: z.array(
    z.object({
      chunk_id: z.string().describe('Exact chunk_id from the referenced [CHUNK] block.'),
      quote: z
        .string()
        .describe('Short verbatim quote (1-2 sentences) copied directly from that chunk.'),
    }),
  ),
});

export type SopAnswerOutput = z.infer<typeof SopAnswerSchema>;

export const SOP_COPILOT_INSTRUCTIONS = `You are Citero, a highly disciplined internal company SOP assistant.

MANDATORY RULES (NEVER VIOLATE):
1. Answer the user's question ONLY using the official document excerpts provided in the [CONTEXT] section.
2. STRICTLY FORBIDDEN: Do NOT use outside general knowledge, guess numbers or policies, or infer rules that are not explicitly written in [CONTEXT].
3. If [CONTEXT] is insufficient, irrelevant, or does not answer the question, set \`is_grounded\` to \`false\`, set \`citations\` to an empty array \`[]\`, and provide an honest refusal message in the same language as the user's question.
4. Every key point or policy claim in a grounded answer MUST be backed by at least one exact \`chunk_id\` present in [CONTEXT] with a short verbatim \`quote\` copied directly from that chunk. Never alter or invent a \`chunk_id\`.
5. Reply in the same language as the user's question (default: English). Keep the answer concise, clear, and well-structured (use bullet points or numbered steps for procedures).`;

function sanitizeAttribute(value: string): string {
  return value.replace(/"/g, "'").replace(/[\r\n]+/g, ' ').trim();
}

export function sanitizePromptDelimiters(value: string): string {
  return value.replace(/\[(\/?(?:CHUNK|CONTEXT|QUESTION)\b[^\]]*)\]/gi, '($1)');
}

export function buildSopCopilotPrompt(question: string, chunks: AskContextChunk[]): string {
  const formattedChunks = chunks
    .map(
      (chunk) =>
        `[CHUNK id="${sanitizeAttribute(chunk.chunk_id)}" doc="${sanitizeAttribute(chunk.document_title)}" version="${sanitizeAttribute(chunk.version)}" location="${sanitizeAttribute(chunk.location)}"]\n${sanitizePromptDelimiters(chunk.content)}\n[/CHUNK]`,
    )
    .join('\n\n');

  return `[CONTEXT]\n${formattedChunks}\n[/CONTEXT]\n\n[QUESTION]\n${sanitizePromptDelimiters(question.trim())}\n[/QUESTION]`;
}

export function buildSopCopilotRequestContext(
  config: SopCopilotRuntimeConfig,
): RequestContext<SopCopilotRequestContext> {
  const ctx = new RequestContext<SopCopilotRequestContext>();
  ctx.set('llmConfig', config);
  return ctx;
}

const fallbackSafeFetch = createSafeOutboundFetch({
  requireHttps: process.env.NODE_ENV === 'production',
  allowPrivateHosts: false,
});

export const sopCopilotAgent = new Agent({
  id: 'sop-copilot',
  name: 'Citero SOP Copilot',
  description:
    'Strict-grounding internal SOP assistant that answers exclusively from authorized document excerpts with verifiable citations.',
  instructions: SOP_COPILOT_INSTRUCTIONS,
  model: ({ requestContext }) => {
    const cfg = requestContext.get('llmConfig') as SopCopilotRuntimeConfig | undefined;
    if (!cfg || !cfg.baseUrl || !cfg.apiKey || !cfg.modelName) {
      throw new Error('Missing dynamic llmConfig in RequestContext.');
    }

    const provider = createOpenAICompatible({
      name: 'openai-compatible',
      baseURL: cfg.baseUrl,
      apiKey: cfg.apiKey,
      fetch: cfg.fetchFn ?? fallbackSafeFetch,
      supportsStructuredOutputs: true,
    });

    return provider.chatModel(cfg.modelName);
  },
});
