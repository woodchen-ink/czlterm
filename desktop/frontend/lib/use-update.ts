"use client";

import { useCallback, useEffect, useState } from "react";
import { toast } from "sonner";

import { api, Events, onEvent } from "@/lib/api";
import { errorText } from "@/lib/errors";
import { t } from "@/lib/i18n";

/** 在线更新的安装动作与下载进度; 侧栏的「更新」按钮与设置 → 关于共用。 */
export function useUpdateInstaller() {
  const [installing, setInstalling] = useState(false);
  const [progress, setProgress] = useState<{ done: number; total: number } | null>(null);

  useEffect(() => onEvent<{ done: number; total: number }>(Events.updateProgress, setProgress), []);

  const install = useCallback(async () => {
    setInstalling(true);
    try {
      await api.InstallUpdate();
      toast.success(t("正在安装, 完成后自动重新打开"));
    } catch (e) {
      toast.error(errorText(e));
      setInstalling(false);
      setProgress(null);
    }
  }, []);

  const percent = installing && progress?.total ? Math.round((progress.done / progress.total) * 100) : null;
  return { installing, percent, install };
}
