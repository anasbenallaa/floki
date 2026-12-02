import { Link, router, usePage } from '@inertiajs/react';
import { ChevronsUpDownIcon, LogOutIcon, SettingsIcon } from 'lucide-react';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem, useSidebar } from '@/components/ui/sidebar';
import type { User } from '@/types';

export function NavUser() {
    const { user } = usePage().props.auth;
    const { isMobile, setOpenMobile } = useSidebar();

    if (!user) return null;

    function logOut() {
        router.flushAll();
        router.post('/logout');
    }

    return (
        <SidebarMenu>
            <SidebarMenuItem>
                <DropdownMenu>
                    <DropdownMenuTrigger render={<SidebarMenuButton size="lg" />}>
                        <UserSummary user={user} />
                        <ChevronsUpDownIcon className="ml-auto" />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent side={isMobile ? 'top' : 'right'} align="end" className="min-w-56">
                        <DropdownMenuGroup>
                            <DropdownMenuLabel className="flex items-center gap-2 text-foreground">
                                <UserSummary user={user} />
                            </DropdownMenuLabel>
                        </DropdownMenuGroup>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem
                            render={<Link href="/settings/profile" />}
                            onClick={() => setOpenMobile(false)}
                        >
                            <SettingsIcon />
                            Settings
                        </DropdownMenuItem>
                        <DropdownMenuItem onClick={logOut}>
                            <LogOutIcon />
                            Log out
                        </DropdownMenuItem>
                    </DropdownMenuContent>
                </DropdownMenu>
            </SidebarMenuItem>
        </SidebarMenu>
    );
}

function UserSummary({ user }: { user: User }) {
    return (
        <>
            <Avatar>
                <AvatarFallback>{initials(user.name)}</AvatarFallback>
            </Avatar>
            <span className="grid min-w-0 flex-1 text-left leading-tight">
                <span className="truncate font-medium">{user.name}</span>
                <span className="truncate text-muted-foreground">{user.email}</span>
            </span>
        </>
    );
}

function initials(name: string) {
    const words = name.trim().split(/\s+/);

    return [words[0], words.length > 1 ? words[words.length - 1] : '']
        .map((word) => Array.from(word)[0] ?? '')
        .join('')
        .toUpperCase();
}
