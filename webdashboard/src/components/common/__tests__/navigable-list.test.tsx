import { render, screen } from "@testing-library/react";
import React, { createRef } from "react";

import userEvent from "@testing-library/user-event";
import { describe, it, expect, vi, beforeEach } from "vitest";

import type { NavigableListColumn } from "../navigable-list";

import NavigableList from "../navigable-list";

// Mock IntersectionObserver for jsdom
class MockIntersectionObserver {
    observe() { /* empty */ }
    unobserve() { /* empty */ }
    disconnect() { /* empty */ }
}
 
window.IntersectionObserver = MockIntersectionObserver as unknown as typeof IntersectionObserver;

// Mock scroll methods not available in jsdom
Element.prototype.scrollIntoView = vi.fn();
 
Element.prototype.scrollTo = vi.fn();

vi.mock("react-i18next", () => ({
    useTranslation: () => ({
        t: (key: string, fallback?: string) => fallback ?? key,
        i18n: { changeLanguage: () => Promise.resolve(), language: "en" },
    }),
}));

// ---------------------------------------------------------------------------
// Test data
// ---------------------------------------------------------------------------

interface TestItem {
    id: string;
    name: string;
    value: number;
}

const items: TestItem[] = [
    { id: "0", name: "Alpha", value: 10 },
    { id: "1", name: "Beta", value: 20 },
    { id: "2", name: "Charlie", value: 30 },
];

const columns: NavigableListColumn<TestItem>[] = [
    { header: "Name", key: "name", render: (item: TestItem) => item.name },
    { header: "Value", key: "value", render: (item: TestItem) => `${item.value}` },
];

const defaultProps = {
    columns,
    items,
    itemKey: (item: TestItem) => item.id,
    onSelect: vi.fn(),
};

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe("NavigableList", () => {
    beforeEach(() => { vi.clearAllMocks(); });

    // ── Rendering ──────────────────────────────────────────────

    it("renders all items", () => {
        render(<NavigableList {...defaultProps} />);
        expect(screen.getByText("Alpha")).toBeDefined();
        expect(screen.getByText("Beta")).toBeDefined();
        expect(screen.getByText("Charlie")).toBeDefined();
    });

    it("renders column headers", () => {
        render(<NavigableList {...defaultProps} />);
        expect(screen.getByText("Name")).toBeDefined();
        expect(screen.getByText("Value")).toBeDefined();
    });

    it("renders empty state when no items", () => {
        render(<NavigableList {...defaultProps} emptyMessage="Nothing here" items={[]} />);
        expect(screen.getByText("Nothing here")).toBeDefined();
    });

    it("renders loading skeletons when isLoading", () => {
        const { container } = render(<NavigableList {...defaultProps} isLoading items={[]} skeletonRows={3} />);
        const skeletons = container.querySelectorAll(".animate-pulse");
        // 3 skeleton rows (each row has the animate-pulse class)
        expect(skeletons.length).toBe(3);
    });

    it("hides columns with hidden=true", () => {
        const cols: NavigableListColumn<TestItem>[] = [
            ...columns,
            { header: "Secret", key: "secret", render: () => "hidden", hidden: true },
        ];
        render(<NavigableList {...defaultProps} columns={cols} />);
        expect(screen.queryByText("Secret")).toBeNull();
        expect(screen.queryByText("hidden")).toBeNull();
    });

    it("renders opt-in mobile cards without removing the desktop table", () => {
        const { container } = render(
            <NavigableList
                {...defaultProps}
                renderMobileCard={(item) => <article>{item.name} mobile card</article>}
            />
        );

        expect(screen.getByText("Alpha mobile card")).toBeDefined();
        expect(screen.getByText("Alpha")).toBeDefined();
        expect(container.querySelector(".hidden.lg\\:block table")).toBeDefined();
        expect(container.querySelector(".lg\\:hidden")).toBeDefined();
    });

    it("keeps desktop tables horizontally scrollable for wide data", () => {
        const { container } = render(
            <NavigableList
                {...defaultProps}
                renderMobileCard={(item) => <article>{item.name} mobile card</article>}
            />
        );
        const desktop = container.querySelector(".hidden.lg\\:block");
        const scrollContainer = desktop?.querySelector(".overflow-x-auto");
        const table = desktop?.querySelector("table");

        expect(scrollContainer).toBeDefined();
        expect(table?.className).toContain("min-w-[1100px]");
    });

    it.each(["", "full"])("allows vertical page scrolling for unbounded lists (%s)", (maxHeightClass) => {
        render(<NavigableList {...defaultProps} maxHeightClass={maxHeightClass} />);
        const scrollContainer = screen.getByRole("table").parentElement;

        expect(scrollContainer).toHaveClass(maxHeightClass === "full" ? "overflow-x-auto" : "overflow-auto", "overscroll-x-contain");
        expect(scrollContainer).not.toHaveClass("overscroll-contain", "overscroll-y-contain");
    });

    it("keeps bounded lists independently scrollable", () => {
        render(<NavigableList {...defaultProps} maxHeightClass="max-h-[60dvh]" />);

        expect(screen.getByRole("table").parentElement).toHaveClass("overflow-auto", "overscroll-contain", "max-h-[60dvh]");
    });

    // ── Search ─────────────────────────────────────────────────

    it("renders search box when onSearchChange is provided", () => {
        render(
            <NavigableList
                {...defaultProps}
                onSearchChange={vi.fn()}
                searchTestId="test-search"
                searchValue=""
            />
        );
        expect(screen.getByTestId("test-search")).toBeDefined();
    });

    it("does not render search box when onSearchChange is omitted", () => {
        render(<NavigableList {...defaultProps} />);
        expect(screen.queryByTestId("navigable-list-search")).toBeNull();
    });

    // ── Row interaction ────────────────────────────────────────

    it("calls onSelect when a row is clicked", async () => {
        const onSelect = vi.fn();
        const user = userEvent.setup();
        render(<NavigableList {...defaultProps} onSelect={onSelect} />);

        await user.click(screen.getByText("Beta"));
        expect(onSelect).toHaveBeenCalledWith(items[1]);
    });

    it("highlights selected row", () => {
        const { container } = render(
            <NavigableList {...defaultProps} selectedKey="1" />
        );
        const row = container.querySelector("#nav-row-1");
        expect(row?.className).toMatch(/border-l-primary-(400|500)/);
    });

    it("shows active bar on selected row when showActiveBar is true", () => {
        const { container } = render(
            <NavigableList {...defaultProps} selectedKey="1" showActiveBar />
        );
        const bar = container.querySelector(".bg-primary-600.rounded-r-full");
        expect(bar).toBeDefined();
    });

    // ── Keyboard navigation ────────────────────────────────────

    it("ArrowDown moves focus to the next row", async () => {
        const user = userEvent.setup();
        const { container } = render(
            <NavigableList
                {...defaultProps}
                onSearchChange={vi.fn()}
                searchTestId="test-search"
                searchValue=""
            />
        );

        const searchInput = screen.getByTestId("test-search");
        await user.click(searchInput);
        await user.keyboard("{ArrowDown}");

        // Focus should move from 0 to 1 — row 1 should have focused class
        const row1 = container.querySelector("#nav-row-1");
        expect(row1?.className).toContain("border-l-primary-500");
    });

    it("ArrowUp moves focus to the previous row", async () => {
        const user = userEvent.setup();
        const { container } = render(
            <NavigableList
                {...defaultProps}
                onSearchChange={vi.fn()}
                searchTestId="test-search"
                searchValue=""
            />
        );

        const searchInput = screen.getByTestId("test-search");
        await user.click(searchInput);
        // Go down twice, then up once → should be at index 1
        await user.keyboard("{ArrowDown}{ArrowDown}{ArrowUp}");

        const row1 = container.querySelector("#nav-row-1");
        expect(row1?.className).toContain("border-l-primary-500");
    });

    it("Enter calls onSelect with the focused item", async () => {
        const onSelect = vi.fn();
        const user = userEvent.setup();
        render(
            <NavigableList
                {...defaultProps}
                onSearchChange={vi.fn()}
                onSelect={onSelect}
                searchTestId="test-search"
                searchValue=""
            />
        );

        const searchInput = screen.getByTestId("test-search");
        await user.click(searchInput);
        await user.keyboard("{ArrowDown}{Enter}");

        expect(onSelect).toHaveBeenCalledWith(items[1]);
    });

    it("ArrowDown does not go past the last item", async () => {
        const user = userEvent.setup();
        const { container } = render(
            <NavigableList
                {...defaultProps}
                onSearchChange={vi.fn()}
                searchTestId="test-search"
                searchValue=""
            />
        );

        const searchInput = screen.getByTestId("test-search");
        await user.click(searchInput);
        // Press ArrowDown 10 times (more than items.length)
        for (let index = 0; index < 10; index++) {
            await user.keyboard("{ArrowDown}");
        }

        // Should be clamped at last index (2)
        const lastRow = container.querySelector("#nav-row-2");
        expect(lastRow?.className).toContain("border-l-primary-500");
    });

    it("ArrowUp does not go below 0", async () => {
        const user = userEvent.setup();
        const { container } = render(
            <NavigableList
                {...defaultProps}
                onSearchChange={vi.fn()}
                searchTestId="test-search"
                searchValue=""
            />
        );

        const searchInput = screen.getByTestId("test-search");
        await user.click(searchInput);
        // Press ArrowUp when already at 0 — should stay at 0
        await user.keyboard("{ArrowUp}{ArrowUp}");

        // Row 0 should have focus ring (ArrowUp sets hasNavigated=true)
        const firstRow = container.querySelector("#nav-row-0");
        expect(firstRow?.className).toContain("border-l-primary-500");
        // Row 1 should NOT have focus ring
        const secondRow = container.querySelector("#nav-row-1");
        expect(secondRow?.className).not.toContain("border-l-primary-500");
    });

    // ── Sortable headers ───────────────────────────────────────

    it("calls onHeaderClick when a sortable header is clicked", async () => {
        const onSort = vi.fn();
        const user = userEvent.setup();
        const sortableCols: NavigableListColumn<TestItem>[] = [
            { header: "Name", key: "name", onHeaderClick: onSort, render: (item: TestItem) => item.name },
            { header: "Value", key: "value", render: (item: TestItem) => `${item.value}` },
        ];

        render(<NavigableList {...defaultProps} columns={sortableCols} />);
        await user.click(screen.getByText("Name"));
        expect(onSort).toHaveBeenCalledTimes(1);
    });

    it("makes sortable headers have cursor-pointer class", () => {
        const sortableCols: NavigableListColumn<TestItem>[] = [
            { header: "Name", key: "name", onHeaderClick: vi.fn(), render: (item: TestItem) => item.name },
            { header: "Value", key: "value", render: (item: TestItem) => `${item.value}` },
        ];
        const { container } = render(<NavigableList {...defaultProps} columns={sortableCols} />);
        const headers = container.querySelectorAll("th");
        expect(headers[0].className).toContain("cursor-pointer");
        expect(headers[1].className).not.toContain("cursor-pointer");
    });

    // ── Chevrons ───────────────────────────────────────────────

    it("renders chevrons when showChevron is true (default)", () => {
        const { container } = render(<NavigableList {...defaultProps} />);
        const chevrons = container.querySelectorAll("svg.lucide-chevron-right");
        expect(chevrons.length).toBe(items.length);
    });

    it("hides chevrons when showChevron is false", () => {
        const { container } = render(<NavigableList {...defaultProps} showChevron={false} />);
        const chevrons = container.querySelectorAll("svg.lucide-chevron-right");
        expect(chevrons.length).toBe(0);
    });

    // ── Custom row IDs and test IDs ────────────────────────────

    it("sets row IDs with custom rowIdPrefix", () => {
        const { container } = render(
            <NavigableList {...defaultProps} rowIdPrefix="custom-row" />
        );
        expect(container.querySelector("#custom-row-0")).toBeDefined();
        expect(container.querySelector("#custom-row-1")).toBeDefined();
    });

    it("sets data-testid with testIdPrefix", () => {
        render(<NavigableList {...defaultProps} testIdPrefix="item" />);
        expect(screen.getByTestId("item-0")).toBeDefined();
        expect(screen.getByTestId("item-1")).toBeDefined();
        expect(screen.getByTestId("item-2")).toBeDefined();
    });

    // ── Header slot ────────────────────────────────────────────

    it("renders headerSlot content above the table", () => {
        render(
            <NavigableList
                {...defaultProps}
                headerSlot={<div data-testid="custom-header">Filters</div>}
            />
        );
        expect(screen.getByTestId("custom-header")).toBeDefined();
        expect(screen.getByText("Filters")).toBeDefined();
    });

    // ── onKeyDownRef ───────────────────────────────────────────

    it("exposes keyboard handler via onKeyDownRef", () => {
 
        const ref = createRef<((e: React.KeyboardEvent<HTMLInputElement>) => void) | null>() as React.RefObject<((e: React.KeyboardEvent<HTMLInputElement>) => void) | null>;
        ref.current = null;

        render(<NavigableList {...defaultProps} onKeyDownRef={ref} />);
        expect(ref.current).toBeDefined();
        expect(typeof ref.current).toBe("function");
    });
});
