import { router } from '@inertiajs/react';
import { Badge, Banner, Button, InlineStack } from '@xco-agency/corex-ui';
import { FitAddon } from '@xterm/addon-fit';
import { Terminal } from '@xterm/xterm';
import '@xterm/xterm/css/xterm.css';
import { useCallback, useEffect, useRef, useState } from 'react';

import { Page } from '@/components/page';

interface TerminalServer {
    id: number;
    name: string;
    host: string;
    port: number;
    username: string;
    auth_type: 'password' | 'private_key';
    host_key_fingerprint: string | null;
    host_key_algorithm: string | null;
    host_key_pinned_at: string | null;
}

type ConnectionState = 'connecting' | 'connected' | 'disconnected' | 'error' | 'host_key_mismatch';

interface MismatchInfo {
    expected: string;
    actual: string;
    algorithm: string;
}

function xsrfToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export default function ServerTerminal({ server }: { server: TerminalServer }) {
    const containerRef = useRef<HTMLDivElement>(null);
    const termRef = useRef<Terminal | null>(null);
    const fitRef = useRef<FitAddon | null>(null);
    const wsRef = useRef<WebSocket | null>(null);

    const [status, setStatus] = useState<ConnectionState>('connecting');
    const [statusMessage, setStatusMessage] = useState<string>('');
    const [pinnedNotice, setPinnedNotice] = useState<string | null>(null);
    const [fingerprint, setFingerprint] = useState<string | null>(server.host_key_fingerprint);
    const [mismatch, setMismatch] = useState<MismatchInfo | null>(null);
    const [resetting, setResetting] = useState(false);

    const target =
        server.port === 22 ? `${server.username}@${server.host}` : `${server.username}@${server.host}:${server.port}`;

    const disconnect = useCallback(() => {
        const ws = wsRef.current;
        wsRef.current = null;
        if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
            ws.close(1000, 'User disconnected');
        }
        setStatus('disconnected');
        setStatusMessage('Disconnected');
    }, []);

    const connect = useCallback(async () => {
        const term = termRef.current;
        const fit = fitRef.current;
        if (!term || !fit) return;

        // Close any existing socket first.
        if (wsRef.current) {
            wsRef.current.close();
            wsRef.current = null;
        }

        setStatus('connecting');
        setStatusMessage('Requesting terminal session…');
        setMismatch(null);
        setPinnedNotice(null);

        fit.fit();
        const cols = term.cols || 80;
        const rows = term.rows || 24;

        let ticket: string;
        try {
            const resp = await fetch(`/vault/servers/${server.id}/terminal/ticket`, {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': xsrfToken(),
                },
            });

            if (resp.status === 423) {
                router.reload();
                return;
            }
            if (!resp.ok) {
                const body = (await resp.json().catch(() => ({}))) as { message?: string };
                setStatus('error');
                setStatusMessage(body.message ?? `Could not start terminal session (HTTP ${resp.status}).`);
                return;
            }
            const data = (await resp.json()) as { ticket: string };
            ticket = data.ticket;
        } catch {
            setStatus('error');
            setStatusMessage('Network error while requesting a terminal session.');
            return;
        }

        const wsProto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsURL = `${wsProto}//${window.location.host}/vault/servers/${server.id}/terminal/ws?ticket=${encodeURIComponent(ticket)}&cols=${cols}&rows=${rows}`;

        const ws = new WebSocket(wsURL);
        ws.binaryType = 'arraybuffer';
        wsRef.current = ws;

        term.reset();
        term.writeln(`\x1b[90mConnecting to ${target}…\x1b[0m`);

        ws.onmessage = (event) => {
            if (event.data instanceof ArrayBuffer) {
                term.write(new Uint8Array(event.data));
                return;
            }
            if (typeof event.data === 'string') {
                try {
                    const msg = JSON.parse(event.data) as {
                        type: string;
                        fingerprint?: string;
                        algorithm?: string;
                        expected?: string;
                        actual?: string;
                        message?: string;
                        reason?: string;
                    };
                    if (msg.type === 'host_key_pinned' && msg.fingerprint) {
                        setFingerprint(msg.fingerprint);
                        setPinnedNotice(
                            `First connection: pinned host key ${msg.fingerprint}${msg.algorithm ? ` (${msg.algorithm})` : ''}.`,
                        );
                    } else if (msg.type === 'ready') {
                        setStatus('connected');
                        setStatusMessage('');
                        if (msg.fingerprint) setFingerprint(msg.fingerprint);
                        term.focus();
                    } else if (msg.type === 'host_key_mismatch') {
                        setStatus('host_key_mismatch');
                        setMismatch({
                            expected: msg.expected ?? '',
                            actual: msg.actual ?? '',
                            algorithm: msg.algorithm ?? '',
                        });
                        setStatusMessage(msg.message ?? 'SSH host key mismatch. Connection refused.');
                        term.writeln('\r\n\x1b[31mHost key verification failed. Connection refused.\x1b[0m');
                    } else if (msg.type === 'error') {
                        setStatus('error');
                        setStatusMessage(msg.message ?? 'SSH connection error.');
                        term.writeln(`\r\n\x1b[31m${msg.message ?? 'SSH connection error.'}\x1b[0m`);
                    } else if (msg.type === 'closed') {
                        setStatus('disconnected');
                        const reason = msg.reason ?? 'Session closed';
                        setStatusMessage(reason);
                        term.writeln(`\r\n\x1b[90m[${reason}]\x1b[0m`);
                    }
                } catch {
                    // Ignore malformed control frames.
                }
            }
        };

        ws.onerror = () => {
            setStatus((prev) => (prev === 'host_key_mismatch' ? prev : 'error'));
            setStatusMessage((prev) => prev || 'WebSocket connection failed.');
        };

        ws.onclose = () => {
            if (wsRef.current === ws) {
                wsRef.current = null;
            }
            setStatus((prev) => (prev === 'host_key_mismatch' || prev === 'error' ? prev : 'disconnected'));
        };
    }, [server.id, target]);

    async function resetHostKeyAndReconnect() {
        setResetting(true);
        try {
            const resp = await fetch(`/vault/servers/${server.id}/host-key`, {
                method: 'DELETE',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'X-XSRF-TOKEN': xsrfToken(),
                },
            });
            if (resp.status === 423) {
                router.reload();
                return;
            }
            if (resp.ok) {
                setFingerprint(null);
                setMismatch(null);
                await connect();
            }
        } finally {
            setResetting(false);
        }
    }

    useEffect(() => {
        const container = containerRef.current;
        if (!container) return;

        const term = new Terminal({
            cursorBlink: true,
            fontSize: 13,
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace',
            scrollback: 5000,
            theme: {
                background: '#0d1117',
                foreground: '#e6edf3',
                cursor: '#e6edf3',
                selectionBackground: '#264f78',
            },
        });
        const fit = new FitAddon();
        term.loadAddon(fit);
        term.open(container);
        fit.fit();

        // Standard copy/paste handling: Cmd/Ctrl+C copies when text is selected, otherwise sends SIGINT.
        term.attachCustomKeyEventHandler((ev) => {
            const isCopy = (ev.metaKey || (ev.ctrlKey && ev.shiftKey)) && ev.key.toLowerCase() === 'c';
            if (isCopy && term.hasSelection()) {
                void navigator.clipboard?.writeText(term.getSelection());
                return false;
            }
            if ((ev.metaKey || (ev.ctrlKey && ev.shiftKey)) && ev.key.toLowerCase() === 'v') {
                return false; // Let browser paste event flow into xterm.
            }
            return true;
        });

        const encoder = new TextEncoder();
        const dataDisposable = term.onData((data) => {
            const ws = wsRef.current;
            if (ws && ws.readyState === WebSocket.OPEN) {
                ws.send(encoder.encode(data));
            }
        });

        const resizeDisposable = term.onResize(({ cols, rows }) => {
            const ws = wsRef.current;
            if (ws && ws.readyState === WebSocket.OPEN) {
                ws.send(JSON.stringify({ type: 'resize', cols, rows }));
            }
        });

        const observer = new ResizeObserver(() => {
            fit.fit();
        });
        observer.observe(container);

        termRef.current = term;
        fitRef.current = fit;

        void connect();

        return () => {
            observer.disconnect();
            dataDisposable.dispose();
            resizeDisposable.dispose();
            const ws = wsRef.current;
            wsRef.current = null;
            if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
                ws.close(1000, 'Page closed');
            }
            term.dispose();
            termRef.current = null;
            fitRef.current = null;
        };
    }, [connect]);

    return (
        <Page
            heading={server.name}
            inlineSize="large"
            backTo={{ label: server.name, href: `/vault/servers/${server.id}` }}
            secondaryActions={
                status === 'connected'
                    ? [{ label: 'Disconnect', tone: 'critical' as const, onClick: disconnect }]
                    : [{ label: 'Reconnect', onClick: () => void connect() }]
            }
        >
            <div className="flex flex-col gap-3">
                <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-neutral-200 bg-white px-3.5 py-2.5 text-xs">
                    <InlineStack gap="small-200" alignItems="center">
                        <Badge tone={badgeTone(status)}>{badgeLabel(status)}</Badge>
                        <span className="font-mono text-neutral-700">{target}</span>
                    </InlineStack>
                    {fingerprint && (
                        <span className="truncate font-mono text-[11px] text-neutral-500" title={fingerprint}>
                            Host key: {fingerprint}
                        </span>
                    )}
                </div>

                {pinnedNotice && (
                    <Banner tone="info" onDismiss={() => setPinnedNotice(null)}>
                        {pinnedNotice}
                    </Banner>
                )}

                {mismatch && (
                    <Banner tone="critical" heading="SSH host key has changed — connection refused">
                        <div className="flex flex-col gap-2">
                            <p>
                                The remote host presented a different SSH host key than the one pinned in your vault.
                                This can indicate a man-in-the-middle attack or a reinstalled server.
                            </p>
                            <div className="rounded-md bg-white/80 p-2 font-mono text-xs break-all text-neutral-900">
                                <div>Expected: {mismatch.expected}</div>
                                <div>Received: {mismatch.actual}</div>
                            </div>
                            <div>
                                <Button
                                    tone="critical"
                                    loading={resetting}
                                    onClick={() => void resetHostKeyAndReconnect()}
                                >
                                    Reset pinned host key & reconnect
                                </Button>
                            </div>
                        </div>
                    </Banner>
                )}

                {status === 'error' && statusMessage && !mismatch && (
                    <Banner tone="critical">
                        <InlineStack gap="small-200" alignItems="center" justifyContent="space-between">
                            <span>{statusMessage}</span>
                            <Button onClick={() => void connect()}>Retry</Button>
                        </InlineStack>
                    </Banner>
                )}

                <div
                    className="overflow-hidden rounded-xl border border-neutral-800 bg-[#0d1117] p-2 shadow-sm"
                    style={{ height: 'calc(100vh - 230px)', minHeight: '420px' }}
                >
                    <div ref={containerRef} className="h-full w-full" />
                </div>

                {statusMessage && status === 'disconnected' && (
                    <p className="text-xs text-neutral-500">{statusMessage}</p>
                )}
            </div>
        </Page>
    );
}

function badgeTone(status: ConnectionState): 'success' | 'critical' | 'warning' | 'neutral' {
    switch (status) {
        case 'connected':
            return 'success';
        case 'error':
        case 'host_key_mismatch':
            return 'critical';
        case 'connecting':
            return 'warning';
        default:
            return 'neutral';
    }
}

function badgeLabel(status: ConnectionState): string {
    switch (status) {
        case 'connected':
            return 'Connected';
        case 'connecting':
            return 'Connecting';
        case 'host_key_mismatch':
            return 'Host key mismatch';
        case 'error':
            return 'Connection error';
        default:
            return 'Disconnected';
    }
}
