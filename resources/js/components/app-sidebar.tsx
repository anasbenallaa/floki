import { Link, usePage } from '@inertiajs/react';
import { BookOpenIcon, LayoutGridIcon } from 'lucide-react';

import { AppLogo } from '@/components/app-logo';
import { NavUser } from '@/components/nav-user';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupLabel,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    useSidebar,
} from '@/components/ui/sidebar';

const links = [{ title: 'Dashboard', href: '/dashboard', icon: LayoutGridIcon }];

export function AppSidebar() {
    const { url, props } = usePage();
    const { setOpenMobile } = useSidebar();
    const path = url.split('?')[0];

    return (
        <Sidebar collapsible="icon" variant="inset">
            <SidebarHeader>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton
                            size="lg"
                            render={<Link href="/dashboard" />}
                            onClick={() => setOpenMobile(false)}
                        >
                            <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-primary text-primary-foreground">
                                <AppLogo className="size-4" />
                            </span>
                            <span className="truncate text-sm font-semibold">{props.name}</span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarHeader>

            <SidebarContent>
                <SidebarGroup>
                    <SidebarGroupLabel>Platform</SidebarGroupLabel>
                    <SidebarMenu>
                        {links.map(({ title, href, icon: Icon }) => (
                            <SidebarMenuItem key={href}>
                                <SidebarMenuButton
                                    tooltip={title}
                                    isActive={path === href}
                                    render={<Link href={href} prefetch />}
                                    onClick={() => setOpenMobile(false)}
                                >
                                    <Icon />
                                    <span>{title}</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>
                        ))}
                    </SidebarMenu>
                </SidebarGroup>
            </SidebarContent>

            <SidebarFooter>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton
                            tooltip="Documentation"
                            render={<a href="https://laravel.com/go/docs" target="_blank" rel="noreferrer" />}
                        >
                            <BookOpenIcon />
                            <span>Documentation</span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
                <NavUser />
            </SidebarFooter>
        </Sidebar>
    );
}
