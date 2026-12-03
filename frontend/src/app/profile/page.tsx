"use client";

import { useQuery } from "@tanstack/react-query";
import { Mail, MapPin, Phone } from "lucide-react";

import { getMe } from "@/lib/api";
import { AppHeader } from "@/components/app-header";
import { ContactField } from "@/components/profile/contact-field";
import { PhotoUploader } from "@/components/profile/photo-uploader";
import { ReadonlyName } from "@/components/profile/readonly-name";
import { SkillsPicker } from "@/components/profile/skills-picker";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";

function ProfileSkeleton() {
  return (
    <div className="grid gap-6 md:grid-cols-[280px_1fr]">
      <Skeleton className="h-80 rounded-xl" />
      <div className="space-y-6">
        <Skeleton className="h-64 rounded-xl" />
        <Skeleton className="h-36 rounded-xl" />
      </div>
    </div>
  );
}

export default function ProfilePage() {
  const { data: me, isPending, error } = useQuery({ queryKey: ["me"], queryFn: getMe });

  return (
    <div className="min-h-screen bg-muted/40">
      <AppHeader />
      <main className="mx-auto w-full max-w-4xl px-4 py-8">
        {isPending ? (
          <ProfileSkeleton />
        ) : error || !me ? (
          <p className="text-center text-sm text-destructive">
            Could not load your profile. Please refresh.
          </p>
        ) : (
          <div className="grid items-start gap-6 md:grid-cols-[280px_1fr]">
            <Card>
              <CardContent className="space-y-4">
                <PhotoUploader profile={me} />
                <ReadonlyName first={me.firstName} last={me.lastName} />
                <p className="text-center font-mono text-sm text-muted-foreground">
                  {me.code}
                </p>
              </CardContent>
            </Card>
            <div className="space-y-6">
              <Card>
                <CardHeader>
                  <CardTitle>Contact information</CardTitle>
                </CardHeader>
                <CardContent className="divide-y">
                  <ContactField field="phone" label="Phone" value={me.phone} icon={<Phone />} />
                  <ContactField field="email" label="Email" value={me.email} icon={<Mail />} />
                  <ContactField
                    field="address"
                    label="Address"
                    value={me.address}
                    icon={<MapPin />}
                    multiline
                  />
                </CardContent>
              </Card>
              <Card>
                <CardHeader>
                  <CardTitle>Skills</CardTitle>
                </CardHeader>
                <CardContent>
                  <SkillsPicker selected={me.skills} />
                </CardContent>
              </Card>
            </div>
          </div>
        )}
      </main>
    </div>
  );
}
