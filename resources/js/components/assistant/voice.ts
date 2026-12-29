import { useEffect, useRef, useState } from 'react';

export type VoiceState = 'idle' | 'recording' | 'transcribing';

/** The longest recording, in seconds. Whisper takes files up to 25 MB. */
const MAX_SECONDS = 5 * 60;

function xsrfToken() {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

    return match ? decodeURIComponent(match[1]) : '';
}

/** The recording format the browser supports: WebM/Opus, or MP4/AAC on Safari. */
function pickMimeType() {
    if (typeof MediaRecorder === 'undefined') return '';
    for (const type of ['audio/webm;codecs=opus', 'audio/webm', 'audio/mp4', 'audio/ogg;codecs=opus']) {
        if (MediaRecorder.isTypeSupported(type)) return type;
    }

    return '';
}

function extensionOf(type: string) {
    if (type.includes('mp4')) return 'm4a';
    if (type.includes('ogg')) return 'ogg';

    return 'webm';
}

/**
 * Records from the microphone and turns the recording into text with the server (OpenAI Whisper).
 * onText gets the transcript; onError gets a message to show.
 */
export function useVoice(onText: (text: string) => void, onError: (message: string) => void) {
    const [state, setState] = useState<VoiceState>('idle');
    const [seconds, setSeconds] = useState(0);
    const recorder = useRef<MediaRecorder | null>(null);
    const stream = useRef<MediaStream | null>(null);
    const chunks = useRef<Blob[]>([]);
    const timer = useRef<number | undefined>(undefined);
    const cancelled = useRef(false);
    const alive = useRef(true);
    const handlers = useRef({ onText, onError });
    handlers.current = { onText, onError };

    const supported =
        typeof window !== 'undefined' &&
        !!navigator.mediaDevices?.getUserMedia &&
        typeof MediaRecorder !== 'undefined' &&
        window.isSecureContext;

    function release() {
        window.clearInterval(timer.current);
        stream.current?.getTracks().forEach((track) => track.stop());
        stream.current = null;
        recorder.current = null;
    }

    useEffect(() => {
        alive.current = true;

        return () => {
            alive.current = false;
            cancelled.current = true;
            if (recorder.current && recorder.current.state !== 'inactive') recorder.current.stop();
            release();
        };
    }, []);

    async function upload(blob: Blob, extension: string) {
        setState('transcribing');
        const body = new FormData();
        body.append('audio', blob, 'voice.' + extension);
        try {
            const response = await fetch('/assistant/transcriptions', {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-XSRF-TOKEN': xsrfToken(),
                },
                body,
            });
            const data = (await response.json().catch(() => ({}))) as { text?: string; message?: string };
            if (!alive.current) return;
            if (response.status === 401 || response.status === 419) {
                handlers.current.onError('Your session ended. Reload the page and sign in again.');
            } else if (response.status === 429) {
                handlers.current.onError('Too many recordings. Wait a minute and try again.');
            } else if (!response.ok) {
                handlers.current.onError(data.message ?? "The recording couldn't be turned into text. Try again.");
            } else if (!data.text?.trim()) {
                handlers.current.onError('Nothing was heard. Try again and speak closer to the microphone.');
            } else {
                handlers.current.onText(data.text.trim());
            }
        } catch {
            if (alive.current) handlers.current.onError("The recording couldn't be sent. Check your connection.");
        } finally {
            if (alive.current) setState('idle');
        }
    }

    async function start() {
        if (state !== 'idle') return;
        cancelled.current = false;
        let media: MediaStream;
        try {
            media = await navigator.mediaDevices.getUserMedia({ audio: true });
        } catch (error) {
            const name = error instanceof DOMException ? error.name : '';
            handlers.current.onError(
                name === 'NotAllowedError' || name === 'SecurityError'
                    ? 'Microphone access was denied. Allow the microphone for Floki in your browser settings.'
                    : name === 'NotFoundError'
                      ? 'No microphone was found.'
                      : "The microphone couldn't be started.",
            );
            return;
        }
        if (!alive.current) {
            media.getTracks().forEach((track) => track.stop());
            return;
        }
        const mimeType = pickMimeType();
        let rec: MediaRecorder;
        try {
            rec = mimeType ? new MediaRecorder(media, { mimeType }) : new MediaRecorder(media);
        } catch {
            media.getTracks().forEach((track) => track.stop());
            handlers.current.onError("This browser can't record audio.");
            return;
        }
        stream.current = media;
        recorder.current = rec;
        chunks.current = [];
        rec.ondataavailable = (event) => {
            if (event.data.size > 0) chunks.current.push(event.data);
        };
        rec.onstop = () => {
            const type = rec.mimeType || mimeType || 'audio/webm';
            const blob = new Blob(chunks.current, { type });
            const wasCancelled = cancelled.current;
            release();
            if (wasCancelled || !alive.current) {
                setState('idle');
                return;
            }
            if (blob.size === 0) {
                setState('idle');
                handlers.current.onError('Nothing was recorded. Try again.');
                return;
            }
            void upload(blob, extensionOf(type));
        };
        rec.start();
        setSeconds(0);
        setState('recording');
        const started = Date.now();
        timer.current = window.setInterval(() => {
            const elapsed = Math.floor((Date.now() - started) / 1000);
            setSeconds(elapsed);
            if (elapsed >= MAX_SECONDS) stop();
        }, 250);
    }

    function stop() {
        if (recorder.current && recorder.current.state !== 'inactive') recorder.current.stop();
    }

    function cancel() {
        cancelled.current = true;
        if (recorder.current && recorder.current.state !== 'inactive') recorder.current.stop();
        else release();
        setState('idle');
    }

    function toggle() {
        if (state === 'recording') stop();
        else if (state === 'idle') void start();
    }

    return { state, seconds, supported, toggle, stop, cancel };
}

export function clock(seconds: number) {
    return Math.floor(seconds / 60) + ':' + String(seconds % 60).padStart(2, '0');
}
