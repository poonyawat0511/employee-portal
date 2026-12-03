import { Lock } from "lucide-react";

export function ReadonlyName({ first, last }: { first: string; last: string }) {
  return (
    <div className="space-y-1 text-center">
      <div className = "flex items-center justify-center gap-2">  
      <Lock className="size-3" />
      <h1 className="text-xl font-semibold tracking-tight">
        {first} {last}
      </h1>
      </div>
      <p className="flex items-center justify-center gap-1.5 text-xs text-muted-foreground">
        Name is managed by HR and cannot be edited
      </p>
    </div>
  );
}
