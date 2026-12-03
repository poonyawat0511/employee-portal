"use client";

import { useEffect, useRef, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Camera, Loader2 } from "lucide-react";
import { toast } from "sonner";

import { ApiError, uploadPhoto } from "@/lib/api";
import type { Profile } from "@/lib/types";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";

const MAX_BYTES = 2 * 1024 * 1024;
const ALLOWED = ["image/jpeg", "image/png", "image/webp"];

export function PhotoUploader({ profile }: { profile: Profile }) {
  const queryClient = useQueryClient();
  const inputRef = useRef<HTMLInputElement>(null);
  const [preview, setPreview] = useState<string | null>(null);

  // Revoke the object URL when it is replaced or the component unmounts.
  useEffect(() => {
    return () => {
      if (preview) URL.revokeObjectURL(preview);
    };
  }, [preview]);

  const mutation = useMutation({
    mutationFn: uploadPhoto,
    onSuccess: (updated) => {
      queryClient.setQueryData(["me"], updated);
      toast.success("Photo updated");
    },
    onError: (err) => {
      if (err instanceof ApiError && err.status === 401) return;
      toast.error(err.message || "Upload failed");
    },
    onSettled: () => setPreview(null),
  });

  const onPick = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = ""; // allow re-picking the same file
    if (!file) return;
    if (!ALLOWED.includes(file.type)) {
      toast.error("Photo must be a JPEG, PNG or WebP image");
      return;
    }
    if (file.size > MAX_BYTES) {
      toast.error("Photo must be 2 MB or smaller");
      return;
    }
    setPreview(URL.createObjectURL(file));
    mutation.mutate(file);
  };

  const initials = `${profile.firstName[0] ?? ""}${profile.lastName[0] ?? ""}`;

  return (
    <div className="flex flex-col items-center gap-3">
      <div className="relative">
        <Avatar className="size-32 text-3xl after:hidden ring-4 ring-background shadow-md">
          <AvatarImage src={preview ?? profile.photoUrl ?? undefined} alt="Profile photo" />
          <AvatarFallback className="text-3xl font-medium">{initials}</AvatarFallback>
        </Avatar>
        {mutation.isPending && (
          <div className="absolute inset-0 flex items-center justify-center rounded-full bg-background/60">
            <Loader2 className="size-6 animate-spin" />
          </div>
        )}
      </div>
      <input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        className="hidden"
        onChange={onPick}
      />
      <Button
        variant="outline"
        size="sm"
        disabled={mutation.isPending}
        onClick={() => inputRef.current?.click()}
      >
        <Camera />
        Change photo
      </Button>
      <p className="text-xs text-muted-foreground">JPEG, PNG or WebP, up to 2 MB</p>
    </div>
  );
}
