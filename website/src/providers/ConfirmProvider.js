'use client';

import { createContext, useCallback, useRef, useState } from 'react';
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from '@/components/shadcn/alert-dialog';
import { Field, FieldLabel } from '@/components/shadcn/field';
import { Input } from '@/components/shadcn/input';

export const ConfirmContext = createContext(null);

// ConfirmProvider shows the confirmation dialogs that useConfirm asks for. With confirmationText, the action stays
// disabled until that text is typed, for actions that delete a lot.
export function ConfirmProvider({ children }) {
    const [options, setOptions] = useState(null);
    const [typed, setTyped] = useState('');
    const resolveRef = useRef(null);

    const confirm = useCallback((value) => new Promise((resolve) => {
        resolveRef.current = resolve;
        setTyped('');
        setOptions(value);
    }), []);

    const close = (result) => {
        resolveRef.current?.(result);
        resolveRef.current = null;
        setOptions(null);
    };

    return (
        <ConfirmContext.Provider value={confirm}>
            {children}
            <AlertDialog open={options !== null} onOpenChange={(open) => !open && close(false)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>{options?.title}</AlertDialogTitle>
                        <AlertDialogDescription>{options?.description}</AlertDialogDescription>
                    </AlertDialogHeader>
                    {
                        options?.confirmationText
                            ? <Field>
                                <FieldLabel htmlFor="confirmation">Type <span className="font-mono font-semibold">{options.confirmationText}</span> to confirm</FieldLabel>
                                <Input id="confirmation" value={typed} onChange={(event) => setTyped(event.target.value)} autoComplete="off" />
                            </Field>
                            : null
                    }
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                        <AlertDialogAction
                            variant={options?.destructive ? 'destructive' : 'default'}
                            disabled={Boolean(options?.confirmationText) && typed !== options?.confirmationText}
                            onClick={() => close(true)}
                        >
                            {options?.confirmLabel ?? 'Confirm'}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </ConfirmContext.Provider>
    );
}