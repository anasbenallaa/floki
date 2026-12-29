import { useForm } from '@inertiajs/react';
import {
    Banner,
    BlockStack,
    Button,
    Card,
    Checkbox,
    InlineStack,
    PasswordField,
    Select,
    Text,
    TextField,
} from '@xco-agency/corex-ui';
import { useState } from 'react';

import { Form } from '@/components/form';
import { Page } from '@/components/page';

interface Props {
    provider: 'deepseek' | 'openai';
    baseUrl: string;
    model: string;
    fallback: boolean;
    hasApiKey: boolean;
    hasAccessToken: boolean;
    hasOpenAIApiKey: boolean;
    openAIConfigured: boolean;
    deepseekConfigured: boolean;
}

function xsrfToken() {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

    return match ? decodeURIComponent(match[1]) : '';
}

export default function AI(props: Props) {
    const form = useForm({
        provider: props.provider,
        base_url: props.baseUrl,
        model: props.model,
        api_key: '',
        access_client_id: '',
        access_client_secret: '',
        clear_api_key: false,
        clear_access: false,
        openai_api_key: '',
        clear_openai_api_key: false,
        fallback: props.fallback,
    });
    const [testing, setTesting] = useState(false);
    const [result, setResult] = useState<{ ok: boolean; message: string }>();
    const local = form.data.provider === 'openai';

    function save() {
        form.patch('/settings/ai', {
            onSuccess: () =>
                form.setData((data) => ({
                    ...data,
                    api_key: '',
                    access_client_id: '',
                    access_client_secret: '',
                    openai_api_key: '',
                })),
        });
    }

    async function test() {
        setTesting(true);
        setResult(undefined);
        try {
            const response = await fetch('/settings/ai/test', {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    'Content-Type': 'application/json',
                    Accept: 'application/json',
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-XSRF-TOKEN': xsrfToken(),
                },
                body: JSON.stringify(form.data),
            });
            setResult((await response.json()) as { ok: boolean; message: string });
        } catch {
            setResult({ ok: false, message: "The test couldn't be run." });
        } finally {
            setTesting(false);
        }
    }

    return (
        <Page heading="AI" inlineSize="small">
            <Form processing={form.processing} onSubmit={save}>
                <Card heading="Model of the assistant">
                    <BlockStack gap="small">
                        <Select
                            label="Provider"
                            value={form.data.provider}
                            options={[
                                { label: 'DeepSeek', value: 'deepseek' },
                                { label: 'Ollama / OpenAI-compatible', value: 'openai' },
                            ]}
                            onChange={(provider) => form.setData('provider', provider as Props['provider'])}
                            error={form.errors.provider}
                        />
                        {!props.deepseekConfigured && (
                            <Text color="subdued">DeepSeek isn't configured on the server (DEEPSEEK_API_KEY).</Text>
                        )}
                        {local && (
                            <>
                                <TextField
                                    label="Base URL"
                                    value={form.data.base_url}
                                    placeholder="https://qwen.example.com/v1"
                                    onChange={(value) => form.setData('base_url', value)}
                                    error={form.errors.base_url}
                                />
                                <TextField
                                    label="Model"
                                    value={form.data.model}
                                    placeholder="qwen3:14b"
                                    onChange={(value) => form.setData('model', value)}
                                    error={form.errors.model}
                                />
                                <TextField
                                    label="API key (optional)"

                                    value={form.data.api_key}
                                    placeholder={props.hasApiKey ? 'Saved. Type a new one to replace it.' : ''}
                                    autoComplete="off"
                                    onChange={(value) => form.setData('api_key', value)}
                                    error={form.errors.api_key}
                                />
                                {props.hasApiKey && (
                                    <Checkbox
                                        label="Clear the saved API key"
                                        checked={form.data.clear_api_key}
                                        onChange={(checked) => form.setData('clear_api_key', checked)}
                                    />
                                )}
                            </>
                        )}
                    </BlockStack>
                </Card>
                {local && (
                    <Card
                        heading="Cloudflare Access"
                        tooltip="A service token lets Floki through the Cloudflare Access application that protects the tunnel."
                    >
                        <BlockStack gap="small">
                            <TextField
                                label="CF-Access-Client-Id"

                                value={form.data.access_client_id}
                                placeholder={props.hasAccessToken ? 'Saved. Type a new one to replace it.' : ''}
                                autoComplete="off"
                                onChange={(value) => form.setData('access_client_id', value)}
                            />
                            <TextField
                                label="CF-Access-Client-Secret"

                                value={form.data.access_client_secret}
                                placeholder={props.hasAccessToken ? 'Saved. Type a new one to replace it.' : ''}
                                autoComplete="off"
                                onChange={(value) => form.setData('access_client_secret', value)}
                            />
                            {props.hasAccessToken && (
                                <Checkbox
                                    label="Clear the saved service token"
                                    checked={form.data.clear_access}
                                    onChange={(checked) => form.setData('clear_access', checked)}
                                />
                            )}
                        </BlockStack>
                    </Card>
                )}
                <Card
                    heading="Voice"
                    tooltip="The microphone of the assistant turns what you say into text with OpenAI Whisper."
                >
                    <BlockStack gap="small">
                        <PasswordField
                            label="OpenAI API key (voice / Whisper)"
                            value={form.data.openai_api_key}
                            placeholder={props.hasOpenAIApiKey ? '•••••••• saved' : 'sk-…'}
                            autoComplete="new-password"
                            onChange={(value) => form.setData('openai_api_key', value)}
                            error={form.errors.openai_api_key}
                        />
                        <Text color="subdued">
                            {props.hasOpenAIApiKey
                                ? 'A key is saved. Leave this empty to keep it, or type a new one to replace it.'
                                : props.openAIConfigured
                                  ? 'Using OPENAI_API_KEY from the server. A key saved here replaces it.'
                                  : 'Needed for the microphone of the assistant, on the web and in the iOS app.'}
                        </Text>
                        {props.hasOpenAIApiKey && (
                            <Checkbox
                                label="Clear the saved OpenAI key"
                                checked={form.data.clear_openai_api_key}
                                onChange={(checked) => form.setData('clear_openai_api_key', checked)}
                            />
                        )}
                    </BlockStack>
                </Card>
                <Card heading="Fallback">
                    <Checkbox
                        label="Fallback to DeepSeek if unreachable"
                        checked={form.data.fallback}
                        onChange={(checked) => form.setData('fallback', checked)}
                    />
                </Card>
                {result && <Banner tone={result.ok ? 'success' : 'critical'}>{result.message}</Banner>}
                <InlineStack gap="small-200">
                    <Button variant="primary" loading={form.processing} onClick={() => form.patch('/settings/ai')}>
                        Save
                    </Button>
                    <Button loading={testing} onClick={() => void test()}>
                        Test connection
                    </Button>
                </InlineStack>
            </Form>
        </Page>
    );
}
