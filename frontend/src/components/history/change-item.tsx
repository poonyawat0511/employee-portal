import { format } from "date-fns";
import { Camera, Mail, MapPin, Phone, Sparkles, type LucideIcon } from "lucide-react";

import type { Change } from "@/lib/types";

const FIELDS: Record<Change["field"], { label: string; icon: LucideIcon }> = {
  phone: { label: "Phone", icon: Phone },
  email: { label: "Email", icon: Mail },
  address: { label: "Address", icon: MapPin },
  photo: { label: "Photo", icon: Camera },
  skills: { label: "Skills", icon: Sparkles },
};

/** Turns a raw change value into display text. Pure; tolerant of null/unknown shapes. */
export function formatValue(field: Change["field"], value: unknown): string {
  if (field === "skills") {
    const names = Array.isArray(value) ? value.map(String) : [];
    return names.length > 0 ? names.join(", ") : "(none)";
  }
  if (field === "photo") {
    return "Photo updated";
  }
  if (typeof value !== "string" || value === "") {
    return "(empty)";
  }
  return value;
}

export function ChangeItem({ change }: { change: Change }) {
  const { label, icon: Icon } = FIELDS[change.field];
  const isPhoto = change.field === "photo";

  return (
    <li className="flex items-start gap-3 py-3">
      <Icon className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
      <div className="min-w-0 flex-1 space-y-1">
        <p className="text-sm font-medium">{label}</p>
        {isPhoto ? (
          <p className="text-sm text-muted-foreground">{formatValue("photo", change.newValue)}</p>
        ) : (
          <p className="break-words text-sm">
            <span className="text-muted-foreground line-through">
              {formatValue(change.field, change.oldValue)}
            </span>
            <span className="mx-2 text-muted-foreground">→</span>
            <span>{formatValue(change.field, change.newValue)}</span>
          </p>
        )}
      </div>
      <time
        dateTime={change.changedAt}
        className="shrink-0 font-mono text-xs text-muted-foreground"
      >
        {format(new Date(change.changedAt), "HH:mm")}
      </time>
    </li>
  );
}
