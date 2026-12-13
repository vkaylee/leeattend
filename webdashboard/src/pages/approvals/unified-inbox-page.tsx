import { CheckCircle2, RefreshCw } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import Button from "@/components/ui/button";
import EmptyState from "@/components/ui/empty-state";
import { Skeleton } from "@/components/ui/skeleton";
import { Typography } from "@/components/ui/typography";
import { cn } from "@/lib/utils";

import { ApprovalBatchToolbar } from "./components/approval-batch-toolbar";
import { ApprovalDetailDrawer } from "./components/approval-detail-drawer";
import { ApprovalItemRow } from "./components/approval-item-row";
import { InboxFilterPanel } from "./components/inbox-filter-panel";
import { RejectionReasonModal } from "./components/rejection-reason-modal";
import { useBatchApproval } from "./hooks/use-batch-approval";
import { useUnifiedInbox } from "./hooks/use-unified-inbox";
import {
  UnifiedApprovalItem,
} from "./types/unified-approvals";

type InboxState = ReturnType<typeof useUnifiedInbox>;
type Translate = ReturnType<typeof useTranslation>["t"];

interface InboxHeaderProps {
  isLoading: boolean;
  pendingCounts: InboxState["pendingCounts"];
  refetchAll: InboxState["refetchAll"];
  t: Translate;
}

function InboxHeader({ t, pendingCounts, isLoading, refetchAll }: InboxHeaderProps) {
  return (
    <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div className="space-y-1">
        <div className="flex items-center gap-3">
          <Typography className="text-2xl font-black tracking-tight" variant="h2">
            {t("approvals.inbox.title", "Hộp thư Phê duyệt")}
          </Typography>
          {pendingCounts.all > 0 && (
            <span
              className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-bold bg-amber-100 text-amber-800 dark:bg-amber-950/80 dark:text-amber-300 border border-amber-200/80 dark:border-amber-800/80"
              data-testid="pending-total-badge"
            >
              {pendingCounts.all} {t("approvals.inbox.pending_badge", "chờ duyệt")}
            </span>
          )}
        </div>
        <Typography
          className="text-xs text-slate-500 dark:text-slate-400"
          variant="p"
        >
          {t(
            "approvals.inbox.subtitle",
            "Quản lý và phê duyệt tập trung các yêu cầu Nghỉ phép, Tăng ca, Giải trình công và Đổi ca"
          )}
        </Typography>
      </div>

      <div className="flex items-center gap-2">
        <Button
          aria-label={t("common.refresh", "Làm mới dữ liệu")}
          className="rounded-xl border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
          data-testid="inbox-refresh-btn"
          disabled={isLoading}
          onClick={() => {
            void refetchAll();
          }}
          size="sm"
          variant="outline"
        >
          <RefreshCw
            className={cn("h-4 w-4 mr-1.5", isLoading && "animate-spin")}
          />
          {t("common.refresh", "Làm mới")}
        </Button>
      </div>
    </div>
  );
}

interface InboxSelectionHeaderProps {
  clearSelection: InboxState["clearSelection"];
  filter: InboxState["filter"];
  isAllSelected: boolean;
  items: InboxState["items"];
  selectAll: InboxState["selectAll"];
  t: Translate;
}

function InboxSelectionHeader({ t, filter, items, isAllSelected, clearSelection, selectAll }: InboxSelectionHeaderProps) {
  return (
    <>
      {filter.status === "pending" && items.length > 0 && (
        <div className="flex items-center justify-between px-2 text-xs font-semibold text-slate-500 dark:text-slate-400">
          <label className="flex items-center gap-2 cursor-pointer select-none">
            <input
              aria-label={t("approvals.select_all", "Chọn tất cả đơn chờ duyệt")}
              checked={isAllSelected}
              className="h-4 w-4 rounded border-slate-300 text-primary-600 focus:ring-primary-500 cursor-pointer"
              data-testid="select-all-checkbox"
              onChange={() => {
                if (isAllSelected) clearSelection();
                else selectAll();
              }}
              type="checkbox"
            />
            <span>
              {isAllSelected
                ? t("approvals.unselect_all", "Bỏ chọn tất cả")
                : t("approvals.select_all", "Chọn tất cả đơn chờ duyệt")}
            </span>
          </label>

          <span>
            {t("approvals.showing_count", "Hiển thị {{count}} yêu cầu", {
              count: items.length,
            })}
          </span>
        </div>
      )}
    </>
  );
}

interface InboxListProps {
  handleQuickApprove: (item: UnifiedApprovalItem) => Promise<void>;
  handleQuickRejectPrompt: (item: UnifiedApprovalItem) => void;
  isLoading: boolean;
  isProcessing: boolean;
  items: InboxState["items"];
  selectedIds: InboxState["selectedIds"];
  setSelectedItem: InboxState["setSelectedItem"];
  t: Translate;
  toggleSelect: InboxState["toggleSelect"];
}

function InboxList({ t, isLoading, items, isProcessing, selectedIds, setSelectedItem, toggleSelect, handleQuickApprove, handleQuickRejectPrompt }: InboxListProps) {
  return (
    <>
      {isLoading ? (
        <div className="space-y-3" data-testid="inbox-skeleton-list">
          {Array.from({ length: 5 }).map((_, i) => (
            <Skeleton className="h-20 w-full rounded-2xl" key={i} />
          ))}
        </div>
      ) : items.length === 0 ? (
        <div className="py-12" data-testid="inbox-empty-state">
          <EmptyState
            description={t(
              "approvals.inbox.empty_desc",
              "Không tìm thấy yêu cầu phê duyệt nào phù hợp với bộ lọc hiện tại"
            )}
            icon={<CheckCircle2 className="h-12 w-12 text-emerald-500" />}
            title={t("approvals.inbox.empty_title", "Không có yêu cầu chờ xử lý")}
          />
        </div>
      ) : (
        <div className="space-y-3" data-testid="inbox-items-container">
          {items.map((item) => (
            <ApprovalItemRow
              isProcessing={isProcessing}
              isSelected={selectedIds.has(item.id)}
              item={item}
              key={item.id}
              onClick={setSelectedItem}
              onQuickApprove={handleQuickApprove}
              onQuickReject={handleQuickRejectPrompt}
              onToggleSelect={toggleSelect}
            />
          ))}
        </div>
      )}
    </>
  );
}


export default function UnifiedInboxPage() {
  const { t } = useTranslation();
  const {
    items,
    pendingCounts,
    isLoading,
    filter,
    setFilter,
    selectedIds,
    toggleSelect,
    selectAll,
    clearSelection,
    isAllSelected,
    selectedItem,
    setSelectedItem,
    refetchAll,
  } = useUnifiedInbox();

  const { batchApprove, batchReject, isProcessing } = useBatchApproval();

  // Rejection modal state
  const [rejectingItems, setRejectingItems] = useState<UnifiedApprovalItem[]>(
    []
  );
  const [isRejectModalOpen, setIsRejectModalOpen] = useState(false);

  // ── Handlers ──────────────────────────────────────────────────────────
  const handleBatchApprove = async () => {
    const selected = items.filter(
      (i) => selectedIds.has(i.id) && i.status === "pending"
    );
    if (selected.length === 0) return;
    const res = await batchApprove(selected);
    if (res.succeeded.length > 0) {
      clearSelection();
    }
  };

  const handleBatchRejectPrompt = () => {
    const selected = items.filter(
      (i) => selectedIds.has(i.id) && i.status === "pending"
    );
    if (selected.length === 0) return;
    setRejectingItems(selected);
    setIsRejectModalOpen(true);
  };

  const handleQuickApprove = async (item: UnifiedApprovalItem) => {
    await batchApprove([item]);
    if (selectedItem?.id === item.id) {
      setSelectedItem(null);
    }
  };

  const handleQuickRejectPrompt = (item: UnifiedApprovalItem) => {
    setRejectingItems([item]);
    setIsRejectModalOpen(true);
  };

  const handleConfirmRejection = async (reason: string) => {
    const res = await batchReject(rejectingItems, reason);
    if (res.succeeded.length > 0) {
      setIsRejectModalOpen(false);
      setRejectingItems([]);
      clearSelection();
      if (selectedItem && rejectingItems.some((i) => i.id === selectedItem.id)) {
        setSelectedItem(null);
      }
    }
  };


  return (
    <div
      className="space-y-6 pb-28 animate-in fade-in duration-500"
      data-testid="unified-inbox-page"
    >
      <InboxHeader
        isLoading={isLoading}
        pendingCounts={pendingCounts}
        refetchAll={refetchAll}
        t={t}
      />
      <InboxFilterPanel filter={filter} pendingCounts={pendingCounts} setFilter={setFilter} t={t} />
      <InboxSelectionHeader
        clearSelection={clearSelection}
        filter={filter}
        isAllSelected={isAllSelected}
        items={items}
        selectAll={selectAll}
        t={t}
      />
      <InboxList
        handleQuickApprove={handleQuickApprove}
        handleQuickRejectPrompt={handleQuickRejectPrompt}
        isLoading={isLoading}
        isProcessing={isProcessing}
        items={items}
        selectedIds={selectedIds}
        setSelectedItem={setSelectedItem}
        t={t}
        toggleSelect={toggleSelect}
      />

      {/* ── Floating Batch Action Toolbar ────────────────────────────── */}
      <ApprovalBatchToolbar
        isProcessing={isProcessing}
        onApproveAll={handleBatchApprove}
        onClearSelection={clearSelection}
        onRejectAll={handleBatchRejectPrompt}
        selectedCount={selectedIds.size}
      />

      {/* ── Slide-over Detail Drawer ─────────────────────────────────── */}
      <ApprovalDetailDrawer
        isOpen={selectedItem !== null}
        isProcessing={isProcessing}
        item={selectedItem}
        onApprove={handleQuickApprove}
        onClose={() => { setSelectedItem(null); }}
        onReject={handleQuickRejectPrompt}
      />

      {/* ── Rejection Reason Modal ───────────────────────────────────── */}
      <RejectionReasonModal
        isOpen={isRejectModalOpen}
        isProcessing={isProcessing}
        itemCount={rejectingItems.length}
        onClose={() => {
          setIsRejectModalOpen(false);
          setRejectingItems([]);
        }}
        onConfirm={handleConfirmRejection}
      />
    </div>
  );
}
