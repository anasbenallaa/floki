import type { ReactNode } from 'react';

import { SaveBar } from '@/components/save-bar';

/** Fills the window with an editor, which brings its own navigation. */
export default function EditorLayout({ children }: { children: ReactNode }) {
    return (
        <div className="h-svh overflow-hidden">
            <SaveBar>{children}</SaveBar>
        </div>
    );
}
