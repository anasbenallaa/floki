import { MonitorIcon, MoonIcon, SunIcon } from 'lucide-react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { type Appearance as Mode, useAppearance } from '@/hooks/use-appearance';

const modes = [
    { value: 'light', label: 'Light', icon: SunIcon },
    { value: 'dark', label: 'Dark', icon: MoonIcon },
    { value: 'system', label: 'System', icon: MonitorIcon },
] as const;

export default function Appearance() {
    const { appearance, setAppearance } = useAppearance();

    return (
        <Card>
            <CardHeader>
                <CardTitle>Appearance</CardTitle>
                <CardDescription>Choose how the app looks on this device.</CardDescription>
            </CardHeader>
            <CardContent>
                <ToggleGroup
                    aria-label="Appearance"
                    variant="outline"
                    spacing={0}
                    value={[appearance]}
                    onValueChange={([mode]) => mode && setAppearance(mode as Mode)}
                >
                    {modes.map(({ value, label, icon: Icon }) => (
                        <ToggleGroupItem key={value} value={value}>
                            <Icon />
                            {label}
                        </ToggleGroupItem>
                    ))}
                </ToggleGroup>
            </CardContent>
        </Card>
    );
}

Appearance.layout = { breadcrumbs: [{ title: 'Appearance settings', href: '/settings/appearance' }] };
