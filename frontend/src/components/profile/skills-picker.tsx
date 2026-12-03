"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Plus } from "lucide-react";
import { toast } from "sonner";

import { ApiError, getSkills, setSkills } from "@/lib/api";
import type { Profile, Skill } from "@/lib/types";
import { cn } from "@/lib/utils";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { ConfirmDialog } from "@/components/confirm-dialog";

export function SkillsPicker({ selected }: { selected: Skill[] }) {
  const queryClient = useQueryClient();
  const [ids, setIds] = useState<number[]>(selected.map((s) => s.id));
  const [confirming, setConfirming] = useState(false);
  const { data: all = [] } = useQuery({ queryKey: ["skills"], queryFn: getSkills });

  const savedIds = selected.map((s) => s.id);
  const changed =
    ids.length !== savedIds.length || ids.some((id) => !savedIds.includes(id));

  const mutation = useMutation({
    mutationFn: () => setSkills(ids),
    onSuccess: (skills) => {
      queryClient.setQueryData<Profile>(["me"], (old) =>
        old ? { ...old, skills } : old,
      );
      toast.success("Skills updated");
      setConfirming(false);
    },
    onError: (err) => {
      setConfirming(false);
      if (err instanceof ApiError && err.status === 401) return;
      toast.error(err.message || "Could not save skills");
    },
  });

  const toggle = (id: number) =>
    setIds((cur) => (cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]));

  // Badges come from the options list plus the saved profile skills, so they show
  // immediately while the options are still loading.
  const known = new Map<number, Skill>();
  for (const s of [...selected, ...all]) known.set(s.id, s);
  const chosen = ids
    .flatMap((id) => known.get(id) ?? [])
    .sort((a, b) => a.name.localeCompare(b.name));
  const added = chosen.filter((s) => !savedIds.includes(s.id));
  const removed = selected.filter((s) => !ids.includes(s.id));

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-2">
        {chosen.length === 0 && (
          <p className="text-sm text-muted-foreground">No skills selected.</p>
        )}
        {chosen.map((s) => (
          <Badge key={s.id} variant="secondary" className="h-6 px-2.5 text-sm">
            {s.name}
          </Badge>
        ))}
      </div>
      <div className="flex gap-2">
        <Popover>
          <PopoverTrigger
            render={
              <Button variant="outline" size="sm">
                <Plus />
                Choose skills
              </Button>
            }
          />
          <PopoverContent align="start" className="w-64 p-0">
            <Command>
              <CommandInput placeholder="Search skills..." />
              <CommandList>
                <CommandEmpty>No skills found.</CommandEmpty>
                <CommandGroup>
                  {all.map((s) => (
                    <CommandItem key={s.id} value={s.name} onSelect={() => toggle(s.id)}>
                      <Check
                        className={cn("size-4", ids.includes(s.id) ? "opacity-100" : "opacity-0")}
                      />
                      {s.name}
                    </CommandItem>
                  ))}
                </CommandGroup>
              </CommandList>
            </Command>
          </PopoverContent>
        </Popover>
        <Button
          size="sm"
          disabled={!changed || mutation.isPending}
          onClick={() => setConfirming(true)}
        >
          {mutation.isPending ? "Saving..." : "Save skills"}
        </Button>
      </div>
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title="Update skills?"
        description="Your skills list is replaced with the selection below."
        confirmLabel="Save skills"
        pending={mutation.isPending}
        onConfirm={() => mutation.mutate()}
      >
        <div className="space-y-3 text-sm">
          <SkillDiff label="Adding" skills={added} variant="default" />
          <SkillDiff label="Removing" skills={removed} variant="outline" strike />
        </div>
      </ConfirmDialog>
    </div>
  );
}

function SkillDiff({
  label,
  skills,
  variant,
  strike,
}: {
  label: string;
  skills: Skill[];
  variant: "default" | "outline";
  strike?: boolean;
}) {
  if (skills.length === 0) return null;
  return (
    <div className="space-y-1.5">
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <div className="flex flex-wrap gap-1.5">
        {skills.map((s) => (
          <Badge key={s.id} variant={variant} className={cn(strike && "line-through")}>
            {s.name}
          </Badge>
        ))}
      </div>
    </div>
  );
}
