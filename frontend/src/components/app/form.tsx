"use client";

import {
  useMutation,
  useQueryClient,
  type QueryKey,
} from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useId, useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { ApiError } from "@/lib/api";
import { cn } from "@/lib/utils";

export function Field({
  label,
  error,
  hint,
  children,
  className,
  htmlFor,
  required,
}: {
  label: React.ReactNode;
  error?: string;
  hint?: React.ReactNode;
  children: React.ReactNode;
  className?: string;
  htmlFor?: string;
  required?: boolean;
}) {
  return (
    <div className={cn("space-y-1.5", className)}>
      <Label htmlFor={htmlFor}>
        {label}
        {required && (
          <span className="text-destructive" aria-hidden>
            {" "}
            *
          </span>
        )}
      </Label>
      {children}
      {error ? (
        <p className="text-sm text-destructive" role="alert">
          {error}
        </p>
      ) : (
        hint && <p className="text-xs text-muted-foreground">{hint}</p>
      )}
    </div>
  );
}

export const selectClass =
  "flex h-10 w-full rounded-xl border border-input bg-card px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50";

export function errorMessage(e: unknown) {
  if (e instanceof ApiError) {
    if (e.demoReadOnly)
      return "Demo-Konto: Änderungen sind in der Demo-Umgebung nicht möglich.";
    if (e.errors.length) return e.errors.map((x) => x.message).join(" · ");
    return e.message;
  }
  return "Es ist ein Fehler aufgetreten.";
}

export function toastError(e: unknown) {
  const demo = e instanceof ApiError && e.demoReadOnly;
  toast[demo ? "info" : "error"](errorMessage(e));
}

/** Mutation mit Erfolgs-/Fehlermeldung und Cache-Invalidierung */
export function useAction<TVars = void, TRes = unknown>(
  fn: (v: TVars) => Promise<TRes>,
  opts: {
    success?: string | ((r: TRes) => string);
    invalidate?: QueryKey[];
    onSuccess?: (r: TRes) => void;
  } = {},
) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSuccess: async (r) => {
      if (opts.success)
        toast.success(
          typeof opts.success === "function" ? opts.success(r) : opts.success,
        );
      await Promise.all(
        (opts.invalidate ?? []).map((k) =>
          qc.invalidateQueries({ queryKey: k }),
        ),
      );
      opts.onSuccess?.(r);
    },
    onError: toastError,
  });
}

export function SubmitButton({
  pending,
  children,
  ...props
}: React.ComponentProps<typeof Button> & { pending?: boolean }) {
  return (
    <Button type="submit" disabled={pending || props.disabled} {...props}>
      {pending && <Loader2 className="animate-spin" aria-hidden />}
      {children}
    </Button>
  );
}

/** Bestätigungsdialog mit optionalem Begründungsfeld */
export function ActionDialog({
  trigger,
  title,
  description,
  confirmLabel,
  destructive,
  reason,
  onConfirm,
  pending,
}: {
  trigger: React.ReactNode;
  title: string;
  description?: React.ReactNode;
  confirmLabel: string;
  destructive?: boolean;
  reason?: {
    label: string;
    required?: boolean;
    minLength?: number;
    placeholder?: string;
  };
  onConfirm: (reason: string) => Promise<unknown> | void;
  pending?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const [text, setText] = useState("");
  const id = useId();
  const min = reason?.required ? (reason.minLength ?? 3) : 0;
  const valid = text.trim().length >= min;
  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        setOpen(o);
        if (!o) setText("");
      }}
    >
      <DialogTrigger asChild>{trigger}</DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description && <DialogDescription>{description}</DialogDescription>}
        </DialogHeader>
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            if (!valid) return;
            try {
              await onConfirm(text.trim());
              setOpen(false);
              setText("");
            } catch {
              /* Meldung kommt aus useAction */
            }
          }}
          className="space-y-4"
        >
          {reason && (
            <Field
              label={reason.label}
              htmlFor={id}
              required={reason.required}
              hint={min ? `Mindestens ${min} Zeichen` : undefined}
            >
              <Textarea
                id={id}
                value={text}
                onChange={(e) => setText(e.target.value)}
                placeholder={reason.placeholder}
                rows={3}
              />
            </Field>
          )}
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setOpen(false)}
            >
              Abbrechen
            </Button>
            <SubmitButton
              pending={pending}
              disabled={!valid}
              variant={destructive ? "destructive" : "default"}
            >
              {confirmLabel}
            </SubmitButton>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

/** Dialog mit eigenem Formular; schließt nach erfolgreichem onSubmit. */
export function FormDialog({
  trigger,
  title,
  description,
  submitLabel,
  onSubmit,
  pending,
  disabled,
  children,
  wide,
}: {
  trigger: React.ReactNode;
  title: string;
  description?: React.ReactNode;
  submitLabel: string;
  onSubmit: () => Promise<unknown>;
  pending?: boolean;
  disabled?: boolean;
  children: React.ReactNode;
  wide?: boolean;
}) {
  const [open, setOpen] = useState(false);
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>{trigger}</DialogTrigger>
      <DialogContent className={cn(wide && "sm:max-w-2xl")}>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description && <DialogDescription>{description}</DialogDescription>}
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={async (e) => {
            e.preventDefault();
            try {
              await onSubmit();
              setOpen(false);
            } catch {
              /* Meldung kommt aus useAction */
            }
          }}
        >
          {children}
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setOpen(false)}
            >
              Abbrechen
            </Button>
            <SubmitButton pending={pending} disabled={disabled}>
              {submitLabel}
            </SubmitButton>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
