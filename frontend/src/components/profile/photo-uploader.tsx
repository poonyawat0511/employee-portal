"use client";

import { useEffect, useRef, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Camera, Loader2 } from "lucide-react";
import { toast } from "sonner";

import { ApiError, uploadPhoto } from "@/lib/api";
import type { Profile } from "@/lib/types";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/confirm-dialog";
import { MAX_PHOTO_BYTES, MAX_PHOTO_MB, PHOTO_TYPES, PHOTO_TYPES_LABEL } from "@/lib/constants";

export function PhotoUploader({ profile }: { profile: Profile }) {
  const queryClient = useQueryClient();
  const inputRef = useRef<HTMLInputElement>(null);
  const [preview, setPreview] = useState<string | null>(null);
  // File picked but not uploaded yet: shown in the confirm dialog first.
  const [pendingFile, setPendingFile] = useState<File | null>(null);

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
      setPendingFile(null);
    },
    onError: (err) => {
      setPendingFile(null);
      if (err instanceof ApiError && err.status === 401) return;
      toast.error(err.message || "Upload failed");
    },
    onSettled: () => setPreview(null),
  });

  const onPick = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = ""; // allow re-picking the same file
    if (!file) return;
    if (!PHOTO_TYPES.includes(file.type)) {
      toast.error(`Photo must be a ${PHOTO_TYPES_LABEL} image`);
      return;
    }
    if (file.size > MAX_PHOTO_BYTES) {
      toast.error(`Photo must be ${MAX_PHOTO_MB} MB or smaller`);
      return;
    }
    setPreview(URL.createObjectURL(file));
    setPendingFile(file);
  };

  const cancel = () => {
    setPendingFile(null);
    setPreview(null);
  };

  const initials = `${profile.firstName[0] ?? ""}${profile.lastName[0] ?? ""}`;

  return (
    <div className="flex flex-col items-center gap-3">
      <div className="relative">
        <Avatar className="size-32 text-3xl after:hidden ring-4 ring-background shadow-md">
          <AvatarImage
            src={(mutation.isPending ? preview : null) ?? profile.photoUrl ?? undefined} alt="Profile photo" />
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
        accept={PHOTO_TYPES.join(",")}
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
      <p className="text-xs text-muted-foreground">
        {PHOTO_TYPES_LABEL}, up to {MAX_PHOTO_MB} MB
      </p>
      <ConfirmDialog
        open={pendingFile !== null}
        onOpenChange={(open) => !open && cancel()}
        title="Update profile photo?"
        description="Your current photo will be replaced."
        confirmLabel="Upload photo"
        pending={mutation.isPending}
        onConfirm={() => pendingFile && mutation.mutate(pendingFile)}
      >
        <div className="flex items-center justify-center gap-4 py-2">
          <Avatar className="size-20 after:hidden">
            <AvatarImage src={profile.photoUrl ?? undefined} alt="Current photo" />
            <AvatarFallback className="text-xl font-medium">{initials}</AvatarFallback>
          </Avatar>
          <span className="text-muted-foreground" aria-hidden>
            &rarr;
          </span>
          <Avatar className="size-28 after:hidden ring-2 ring-primary/30">
            <AvatarImage src={preview ?? undefined} alt="New photo" />
            <AvatarFallback className="text-2xl font-medium">{initials}</AvatarFallback>
          </Avatar>
        </div>
        {pendingFile && (
          <p className="truncate text-center text-xs text-muted-foreground">
            {pendingFile.name} &middot; {(pendingFile.size / 1024).toFixed(0)} KB
          </p>
        )}
      </ConfirmDialog>
    </div>
  );
}
