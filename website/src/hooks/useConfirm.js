import { useContext } from 'react';
import { ConfirmContext } from '@/providers/ConfirmProvider';

// useConfirm returns a function that asks the user to confirm an action and resolves to whether they did
export default function useConfirm() {
    return useContext(ConfirmContext);
}