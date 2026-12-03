"use client";

import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Check, Pencil, X } from "lucide-react";
import { toast } from "sonner";
import { z } from "zod";

import { ApiError, updateContact } from "@/lib/api";
import type { Profile } from "@/lib/types";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { ChangePreview, ConfirmDialog } from "@/components/confirm-dialog";

type Field = "phone" | "email" | "address";

// Mirrors backend validation.
const schemas: Record<Field, z.ZodType<string>> = {
  phone: z
    .string()
    .trim()
    .regex(/^\+?[0-9 -]{9,15}$/, "Enter a valid phone number (9-15 digits)"),
  email: z.string().trim().email("Enter a valid email address"),
  address: z.string().trim().max(500, "Address must be 500 characters or fewer"),
};

interface Props {
  field: Field;
  label: string;
  value: string;
  icon: React.ReactNode;
  multiline?: boolean;
}

export function ContactField({ field, label, value, icon, multiline }: Props) {
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(value);
  const [error, setError] = useState<string | null>(null);
  // Validated value waiting for the user to confirm; null when no dialog is open.
  const [pendingValue, setPendingValue] = useState<string | null>(null);

  const mutation = useMutation({
    mutationFn: (v: string) => updateContact(field, v),
    onSuccess: (profile: Profile) => {
      queryClient.setQueryData(["me"], profile);
      toast.success(`${label} updated`);
      setPendingValue(null);
      setEditing(false);
    },
    onError: (err) => {
      setPendingValue(null);
      if (err instanceof ApiError) {
        if (err.status === 401) return;
        if (err.code === "validation_error") return setError(err.message);
      }
      toast.error(err.message || "Update failed");
    },
  });

  const startEdit = () => {
    setDraft(value);
    setError(null);
    setEditing(true);
  };

  const save = () => {
    const parsed = schemas[field].safeParse(draft);
    if (!parsed.success) return setError(parsed.error.issues[0].message);
    setError(null);
    if (parsed.data === value) return setEditing(false);
    setPendingValue(parsed.data);
  };

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Escape") setEditing(false);
    if (e.key === "Enter" && (!multiline || e.metaKey || e.ctrlKey)) {
      e.preventDefault();
      save();
    }
  };

  const inputProps = {
    id: field,
    autoFocus: true,
    value: draft,
    "aria-invalid": !!error,
    onKeyDown,
    onChange: (
      e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
    ) => {
      setDraft(e.target.value);
      setError(null);
    },
  };

  return (
    <div className="flex gap-3 py-4">
      <div className="mt-0.5 text-muted-foreground [&_svg]:size-4">{icon}</div>
      <div className="min-w-0 flex-1 space-y-1.5">
        <label htmlFor={field} className="text-xs font-medium text-muted-foreground">
          {label}
        </label>
        {editing ? (
          <>
            {multiline ? (
              <Textarea rows={3} {...inputProps} />
            ) : (
              <Input {...inputProps} />
            )}
            {error && <p className="text-sm text-destructive">{error}</p>}
            <div className="flex gap-2 pt-1">
              <Button
                size="sm"
                variant="ghost"
                color="nothing"
                onClick={() => setEditing(false)}
                disabled={mutation.isPending}
              >
                <X />
                Cancel
              </Button>
              <Button size="sm" onClick={save} disabled={mutation.isPending}>
                <Check />
                {mutation.isPending ? "Saving..." : "Save"}
              </Button>
            </div>
          </>
        ) : (
          <div className="flex items-start justify-between gap-2">
            <p className="min-w-0 whitespace-pre-wrap break-words text-sm">
              {value || <span className="text-muted-foreground">Not set</span>}
            </p>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={`Edit ${label}`}
              onClick={startEdit}
            >
              <Pencil />
            </Button>
          </div>
        )}
      </div>
      <ConfirmDialog
        open={pendingValue !== null}
        onOpenChange={(open) => !open && setPendingValue(null)}
        title={`Update ${label.toLowerCase()}?`}
        description="This change is saved to your profile and recorded in your change history."
        confirmLabel="Save change"
        pending={mutation.isPending}
        onConfirm={() => pendingValue !== null && mutation.mutate(pendingValue)}
      >
        <ChangePreview before={value} after={pendingValue ?? ""} />
      </ConfirmDialog>
    </div>
  );
}
