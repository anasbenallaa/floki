import { Card, List, Text } from '@xco-agency/corex-ui';

import { Page } from '@/components/page';

export default function Connect() {
    return (
        <Page heading="Uptime" inlineSize="small">
            <Card heading="Connect Uptime Kuma" description="See here whether your servers and websites are up.">
                <List type="number">
                    <List.Item>In Uptime Kuma, open Settings, then API Keys, and add a key.</List.Item>
                    <List.Item>
                        In the environment variables of this app, set <Text as="strong">UPTIME_KUMA_URL</Text> to the
                        address of Uptime Kuma and <Text as="strong">UPTIME_KUMA_API_KEY</Text> to the key.
                    </List.Item>
                    <List.Item>Restart this app.</List.Item>
                </List>
            </Card>
        </Page>
    );
}
