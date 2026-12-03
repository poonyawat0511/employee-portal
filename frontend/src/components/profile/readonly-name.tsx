import { Lock } from "lucide-react";

export function ReadonlyName({ first, last }: { first: string; last: string }) {
  return (
    <div className="space-y-1 text-center">
      <h1 className="text-xl font-semibold tracking-tight">
        {first} {last}
      </h1>
      <p className="flex items-center justify-center gap-1.5 text-xs text-muted-foreground">
        <Lock className="size-3" />
        Name is managed by HR and cannot be edited
      </p>
    </div>
  );
}
