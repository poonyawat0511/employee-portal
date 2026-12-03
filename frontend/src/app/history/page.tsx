"use client";

import { useQuery } from "@tanstack/react-query";
import { format } from "date-fns";

import { getHistory } from "@/lib/api";
import type { Change } from "@/lib/types";
import { AppHeader } from "@/components/app-header";
import { ChangeItem } from "@/components/history/change-item";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";

// Items arrive newest first; Map preserves insertion order so groups stay newest first.
function groupByDay(items: Change[]): [string, Change[]][] {
  const groups = new Map<string, Change[]>();
  for (const item of items) {
    const day = format(new Date(item.changedAt), "d MMM yyyy");
    const list = groups.get(day);
    if (list) list.push(item);
    else groups.set(day, [item]);
  }
  return [...groups];
}

function HistorySkeleton() {
  return (
    <div className="space-y-6">
      <Skeleton className="h-8 w-72" />
      <Skeleton className="h-40 rounded-xl" />
      <Skeleton className="h-40 rounded-xl" />
    </div>
  );
}

export default function HistoryPage() {
  const { data, isPending, error } = useQuery({ queryKey: ["history"], queryFn: getHistory });

  return (
    <div className="min-h-screen bg-muted/40">
      <AppHeader />
      <main className="mx-auto w-full max-w-4xl px-4 py-8">
        {isPending ? (
          <HistorySkeleton />
        ) : error || !data ? (
          <p className="text-center text-sm text-destructive">
            Could not load your history. Please refresh.
          </p>
        ) : (
          <div className="space-y-6">
            <h1 className="text-2xl font-semibold tracking-tight">
              Change history — last {data.days} days
            </h1>
            {data.items.length === 0 ? (
              <p className="py-12 text-center text-sm text-muted-foreground">
                No changes in the last {data.days} days
              </p>
            ) : (
              groupByDay(data.items).map(([day, changes]) => (
                <Card key={day}>
                  <CardHeader>
                    <CardTitle>{day}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <ul className="divide-y">
                      {changes.map((c) => (
                        <ChangeItem key={c.id} change={c} />
                      ))}
                    </ul>
                  </CardContent>
                </Card>
              ))
            )}
          </div>
        )}
      </main>
    </div>
  );
}
