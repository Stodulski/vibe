import { AlertDialog as AlertDialogPrimitive } from 'radix-ui';
import { AlertDialogCancel, AlertDialogFooter } from '../../ui/alert-dialog';
import { LoadingButton } from '../LoadingButton';

interface ConfirmDialogFooterProps {
  isDestructive: boolean;
  isLoading: boolean;
  cancelLabel: string;
  confirmLabel: string;
  onConfirm: () => void;
}

export function ConfirmDialogFooter({
  isDestructive,
  isLoading,
  cancelLabel,
  confirmLabel,
  onConfirm,
}: ConfirmDialogFooterProps) {
  return (
    <AlertDialogFooter className="mt-6 gap-3 sm:flex-row">
      <AlertDialogCancel disabled={isLoading}>{cancelLabel}</AlertDialogCancel>
      <AlertDialogPrimitive.Action asChild>
        <LoadingButton
          data-slot="alert-dialog-action"
          variant={isDestructive ? 'destructive' : 'default'}
          onClick={(e) => {
            e.preventDefault();
            onConfirm();
          }}
          loading={isLoading}
        >
          {confirmLabel}
        </LoadingButton>
      </AlertDialogPrimitive.Action>
    </AlertDialogFooter>
  );
}
