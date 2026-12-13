import { Info } from "lucide-react";
import { useTranslation } from "react-i18next";

import { Typography } from "@/components/ui/typography";

export const PermissionMatrixFooter = () => {
  const { t } = useTranslation();

  return (
    <div className="bg-slate-50 dark:bg-slate-800/50 p-4 border-t border-slate-100 dark:border-slate-800 flex items-center justify-center gap-2">
      <Info className="w-4 h-4 text-slate-400" />
      <Typography className="text-xs font-medium text-slate-500" variant="p">
        {t("permissions.systemRoleInfo", {
          defaultValue: "System roles (like Admin) have fixed permissions that cannot be modified.",
        })}
      </Typography>
    </div>
  );
};
