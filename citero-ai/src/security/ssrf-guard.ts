import { lookup } from 'node:dns/promises';
import { isIP } from 'node:net';

export class SsrfBlockedError extends Error {
  constructor(message: string) {
    super(message);
    this.name = 'SsrfBlockedError';
  }
}

export type HostLookupFn = (hostname: string) => Promise<string[]>;

export interface OutboundUrlPolicy {
  requireHttps: boolean;
  allowPrivateHosts: boolean;
  lookupHost?: HostLookupFn;
}

const BLOCKED_EXACT_HOSTS = new Set(['localhost', 'metadata.google.internal']);
const BLOCKED_HOST_SUFFIXES = ['.localhost', '.local', '.internal', '.home.arpa'];

export async function defaultHostLookup(hostname: string): Promise<string[]> {
  const records = await lookup(hostname, { all: true, verbatim: true });
  return records.map((record) => record.address);
}

function stripIpv6BracketsAndZone(rawHost: string): string {
  let clean = rawHost.trim().toLowerCase();
  if (clean.startsWith('[') && clean.endsWith(']')) {
    clean = clean.slice(1, -1);
  }
  const zoneIdx = clean.indexOf('%');
  if (zoneIdx !== -1) {
    clean = clean.slice(0, zoneIdx);
  }
  return clean;
}

function parseIpv4ToUint32(ip: string): number | null {
  const parts = ip.split('.');
  if (parts.length !== 4) {
    return null;
  }

  let acc = 0;
  for (const part of parts) {
    if (!/^\d{1,3}$/.test(part)) {
      return null;
    }
    if (part.length > 1 && part.startsWith('0')) {
      return null;
    }
    const octet = Number(part);
    if (octet < 0 || octet > 255) {
      return null;
    }
    acc = ((acc << 8) | octet) >>> 0;
  }

  return acc >>> 0;
}

function inIpv4Cidr(addr: number, base: number, prefixBits: number): boolean {
  const mask = prefixBits === 0 ? 0 : (~0 << (32 - prefixBits)) >>> 0;
  return (addr & mask) >>> 0 === (base & mask) >>> 0;
}

function isBlockedIpv4Uint32(addr: number): boolean {
  return (
    inIpv4Cidr(addr, 0x00000000, 8) ||
    inIpv4Cidr(addr, 0x0a000000, 8) ||
    inIpv4Cidr(addr, 0x64400000, 10) ||
    inIpv4Cidr(addr, 0x7f000000, 8) ||
    inIpv4Cidr(addr, 0xa9fe0000, 16) ||
    inIpv4Cidr(addr, 0xac100000, 12) ||
    inIpv4Cidr(addr, 0xc0000000, 24) ||
    inIpv4Cidr(addr, 0xc0000200, 24) ||
    inIpv4Cidr(addr, 0xc0a80000, 16) ||
    inIpv4Cidr(addr, 0xc6120000, 15) ||
    inIpv4Cidr(addr, 0xc6336400, 24) ||
    inIpv4Cidr(addr, 0xcb007100, 24) ||
    inIpv4Cidr(addr, 0xe0000000, 4) ||
    inIpv4Cidr(addr, 0xf0000000, 4)
  );
}

function expandIpv6ToGroups(rawIpv6: string): number[] | null {
  let working = rawIpv6.toLowerCase();

  const lastColon = working.lastIndexOf(':');
  if (lastColon !== -1 && working.includes('.')) {
    const ipv4Tail = working.slice(lastColon + 1);
    const v4 = parseIpv4ToUint32(ipv4Tail);
    if (v4 === null) {
      return null;
    }
    const high = ((v4 >>> 16) & 0xffff).toString(16);
    const low = (v4 & 0xffff).toString(16);
    working = `${working.slice(0, lastColon)}:${high}:${low}`;
  }

  const doubleColonParts = working.split('::');
  if (doubleColonParts.length > 2) {
    return null;
  }

  const parseSide = (side: string): number[] | null => {
    if (side === '') {
      return [];
    }
    const segments = side.split(':');
    const nums: number[] = [];
    for (const seg of segments) {
      if (!/^[0-9a-f]{1,4}$/.test(seg)) {
        return null;
      }
      nums.push(Number.parseInt(seg, 16));
    }
    return nums;
  };

  if (doubleColonParts.length === 1) {
    const full = parseSide(doubleColonParts[0]);
    return full && full.length === 8 ? full : null;
  }

  const left = parseSide(doubleColonParts[0]);
  const right = parseSide(doubleColonParts[1]);
  if (!left || !right) {
    return null;
  }

  const missing = 8 - (left.length + right.length);
  if (missing < 1) {
    return null;
  }

  return [...left, ...Array<number>(missing).fill(0), ...right];
}

function isBlockedIpv6(ip: string): boolean {
  const groups = expandIpv6ToGroups(ip);
  if (!groups) {
    return true;
  }

  const allZeroPrefix6 =
    groups[0] === 0 &&
    groups[1] === 0 &&
    groups[2] === 0 &&
    groups[3] === 0 &&
    groups[4] === 0;

  if (allZeroPrefix6 && groups[5] === 0 && groups[6] === 0 && (groups[7] === 0 || groups[7] === 1)) {
    return true;
  }

  if (allZeroPrefix6 && (groups[5] === 0xffff || groups[5] === 0x0000)) {
    const embeddedV4 = (((groups[6] & 0xffff) << 16) | (groups[7] & 0xffff)) >>> 0;
    return isBlockedIpv4Uint32(embeddedV4);
  }

  if (groups[0] === 0x0064 && groups[1] === 0xff9b) {
    const nat64V4 = (((groups[6] & 0xffff) << 16) | (groups[7] & 0xffff)) >>> 0;
    if (isBlockedIpv4Uint32(nat64V4)) {
      return true;
    }
  }

  if (groups[0] === 0x2001 && groups[1] === 0x0db8) {
    return true;
  }

  if ((groups[0] & 0xfe00) === 0xfc00) {
    return true;
  }

  if ((groups[0] & 0xffc0) === 0xfe80) {
    return true;
  }

  if ((groups[0] & 0xff00) === 0xff00) {
    return true;
  }

  return false;
}

export function isBlockedIpAddress(rawIp: string): boolean {
  const clean = stripIpv6BracketsAndZone(rawIp);
  const version = isIP(clean);

  if (version === 4) {
    const v4 = parseIpv4ToUint32(clean);
    return v4 === null || isBlockedIpv4Uint32(v4);
  }

  if (version === 6) {
    return isBlockedIpv6(clean);
  }

  const fallbackGroups = expandIpv6ToGroups(clean);
  if (fallbackGroups) {
    return isBlockedIpv6(clean);
  }

  return true;
}

export function isBlockedHostname(rawHost: string): boolean {
  const host = stripIpv6BracketsAndZone(rawHost).replace(/\.$/, '');
  if (!host) {
    return true;
  }
  if (BLOCKED_EXACT_HOSTS.has(host)) {
    return true;
  }
  return BLOCKED_HOST_SUFFIXES.some((suffix) => host.endsWith(suffix));
}

function isLikelyIpLiteral(host: string): boolean {
  if (isIP(host) !== 0) {
    return true;
  }
  if (host.includes(':')) {
    return true;
  }
  if (/^[0-9.]+$/.test(host) || /^0x[0-9a-f]+$/i.test(host)) {
    return true;
  }
  return false;
}

export async function assertSafeOutboundUrl(
  rawUrl: string | URL,
  policy: OutboundUrlPolicy,
  options: { forbidQueryAndHash?: boolean } = {},
): Promise<URL> {
  let parsed: URL;
  try {
    parsed = typeof rawUrl === 'string' ? new URL(rawUrl) : new URL(rawUrl.toString());
  } catch {
    throw new SsrfBlockedError('Outbound URL is not a valid http:// or https:// URL.');
  }

  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    throw new SsrfBlockedError('Outbound URL must use http:// or https://.');
  }

  if (parsed.username || parsed.password) {
    throw new SsrfBlockedError('Outbound URL must not contain embedded credentials.');
  }

  if (options.forbidQueryAndHash && (parsed.search || parsed.hash)) {
    throw new SsrfBlockedError(
      'Base URL must not contain query parameters or URL fragments.',
    );
  }

  if (policy.requireHttps && parsed.protocol !== 'https:') {
    throw new SsrfBlockedError('Outbound LLM Base URL must use HTTPS in production.');
  }

  const host = stripIpv6BracketsAndZone(parsed.hostname);
  if (!host) {
    throw new SsrfBlockedError('Outbound URL contains an empty hostname.');
  }

  if (policy.allowPrivateHosts) {
    return parsed;
  }

  if (isBlockedHostname(host)) {
    throw new SsrfBlockedError(
      'Outbound URL points to a blocked localhost or internal hostname.',
    );
  }

  if (isLikelyIpLiteral(host)) {
    if (isBlockedIpAddress(host)) {
      throw new SsrfBlockedError(
        'Outbound URL points to a blocked local, private, or metadata IP address.',
      );
    }
    return parsed;
  }

  const resolveFn = policy.lookupHost ?? defaultHostLookup;
  let resolvedIps: string[];
  try {
    resolvedIps = await resolveFn(host);
  } catch {
    throw new SsrfBlockedError(`Unable to verify DNS records for outbound host "${host}".`);
  }

  if (!resolvedIps || resolvedIps.length === 0) {
    throw new SsrfBlockedError(`Outbound host "${host}" did not resolve to any IP address.`);
  }

  for (const ip of resolvedIps) {
    if (isBlockedIpAddress(ip)) {
      throw new SsrfBlockedError(
        `Outbound host "${host}" resolves to a forbidden private or internal IP address.`,
      );
    }
  }

  return parsed;
}

export function createSafeOutboundFetch(
  policy: OutboundUrlPolicy,
  baseFetch: typeof fetch = globalThis.fetch,
): typeof fetch {
  return async (input: string | URL | Request, init?: RequestInit): Promise<Response> => {
    const targetUrl =
      typeof input === 'string' || input instanceof URL ? input : input.url;

    await assertSafeOutboundUrl(targetUrl, policy);

    const safeInit: RequestInit = {
      ...init,
      redirect: 'error',
    };

    if (input instanceof Request) {
      const clonedReq = new Request(input, { redirect: 'error' });
      return baseFetch(clonedReq, safeInit);
    }

    return baseFetch(input, safeInit);
  };
}
