"use client";

import { getLocale, t } from "@/lib/i18n";
import { useLanguage } from "@/components/language-provider";

import { useEffect, useState } from "react";
import { BugIcon, DownloadIcon, Loader2Icon, MessageCircleIcon, RefreshCwIcon, StarIcon, TagIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { api, openExternal, type AboutInfo, type UpdateInfo } from "@/lib/api";
import { errorText } from "@/lib/errors";
import { formatBytes } from "@/lib/format";
import { useUpdateInstaller } from "@/lib/use-update";

/** 关于: 版本与在线更新, 以及开源项目的推广入口。 */
export function AboutPanel() {
  useLanguage();
  const [about, setAbout] = useState<AboutInfo | null>(null);
  const [info, setInfo] = useState<UpdateInfo | null>(null);
  const [checking, setChecking] = useState(false);
  const { installing, percent, install } = useUpdateInstaller();

  useEffect(() => {
    api.About().then(setAbout).catch(() => {});
    api
      .GetPendingUpdate()
      .then((p) => p && setInfo(p))
      .catch(() => {});
  }, []);

  async function check() {
    setChecking(true);
    try {
      const r = await api.CheckForUpdate();
      setInfo(r);
      if (!r.available) toast.info(t(r.message || "已是最新版本"));
    } catch (e) {
      toast.error(errorText(e));
    } finally {
      setChecking(false);
    }
  }

  if (!about) return null;
  const rel = info?.available ? info.release : null;

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          {/* 静态导出下没有图片优化服务, 直接用 img。 */}
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src="/logo.png" alt="" className="size-12" />
          <div>
            <p className="text-base font-semibold">czlterm</p>
            <p className="text-muted-foreground text-xs">{t("版本 {0}", about.version)}
            </p>
          </div>
        </div>
        {rel ? (
          <Button onClick={() => void install()} disabled={installing}>
            {installing ? <Loader2Icon className="animate-spin" /> : <DownloadIcon />}
            {percent !== null ? t("下载中 {0}%", percent) : t("更新到 {0}", rel.version)}
          </Button>
        ) : (
          <Button variant="outline" onClick={check} disabled={checking}>
            {checking ? <Loader2Icon className="animate-spin" /> : <RefreshCwIcon />} {t("检查更新")}
            </Button>
        )}
      </div>

      {rel && (
        <div className="bg-secondary space-y-1 rounded-md p-3 text-sm">
          <p className="font-medium">
            {t("{0} 已发布", rel.version)}{rel.assetSize ? ` · ${formatBytes(rel.assetSize)}` : ""}
          </p>
          {rel.notes && <p className="text-muted-foreground czl-scroll max-h-40 overflow-y-auto text-xs whitespace-pre-wrap">{rel.notes}</p>}
          <p className="text-muted-foreground text-xs">{t("安装包下载后先校验 SHA-256, 再替换安装并重新打开。")}
          </p>
        </div>
      )}

      <div className="space-y-3 rounded-md border p-4">
        <p className="text-sm font-medium">{t("czlterm 是开源项目")}
        </p>
        <p className="text-muted-foreground text-sm">
          {t("轻量的 SSH / RDP / VNC 连接管理, 凭据加密保存并可跨电脑同步, 也能直接取自 Vaultwarden, 内置 MCP。代码完全公开, 欢迎使用、反馈与贡献。 如果它帮到了你, 去 GitHub 点个 Star, 或者推荐给身边同样在管服务器的朋友, 这是对项目最大的支持。")}
          </p>
        <div className="flex flex-wrap gap-2">
          <Button size="sm" onClick={() => openExternal(about.projectUrl)}>
            <StarIcon /> {t("在 GitHub 上 Star")}
            </Button>
          {about.forumUrl && (
            <Button size="sm" variant="outline" onClick={() => openExternal(about.forumUrl)}>
              <MessageCircleIcon /> {t("论坛讨论帖")}
              </Button>
          )}
          <Button size="sm" variant="outline" onClick={() => openExternal(about.issuesUrl)}>
            <BugIcon /> {t("反馈问题")}
            </Button>
          <Button size="sm" variant="ghost" onClick={() => openExternal(about.changelogUrl)}>
            <TagIcon /> {t("更新日志")}
            </Button>
        </div>
      </div>

      <LegalLinks />
    </div>
  );
}

/** 服务条款、隐私政策与联系方式统一用官网页面, 按界面语言选中英文版, 在系统浏览器里打开。 */
function LegalLinks() {
  const lang = getLocale() === "en" ? "en" : "cn";
  const links = [
    { label: t("服务条款"), url: `https://www.czl.net/${lang}/tos/` },
    { label: t("隐私政策"), url: `https://www.czl.net/${lang}/privacy/` },
    { label: t("联系我们"), url: `https://www.czl.net/${lang}/contact/` },
  ];
  return (
    <div className="text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
      {links.map((l) => (
        <button key={l.url} type="button" className="hover:text-foreground hover:underline" onClick={() => openExternal(l.url)}>
          {l.label}
        </button>
      ))}
    </div>
  );
}
