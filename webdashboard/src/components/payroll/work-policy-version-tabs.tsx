import type { WorkPolicyVersion } from "@/lib/api/payroll";

import Button from "@/components/ui/button";

interface WorkPolicyVersionTabsProps {
  activeVersion: WorkPolicyVersion | null | undefined;
  onSelect: (id: string) => void;
  versions: WorkPolicyVersion[];
}

export function WorkPolicyVersionTabs({ activeVersion, onSelect, versions }: WorkPolicyVersionTabsProps) {
  return versions.length > 0 ? (
    <div className="flex flex-wrap items-center gap-2">
      {versions.map((version) => (
        <Button
          data-testid={`wp-version-tab-v${version.version_no}`}
          key={version.id}
          onClick={() => { onSelect(version.id); }}
          size="sm"
          variant={activeVersion?.id === version.id ? "primary" : "outline"}
        >
          v{version.version_no} ({version.status})
        </Button>
      ))}
    </div>
  ) : null;
}
