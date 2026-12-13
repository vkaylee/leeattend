import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import React from "react";

import { beforeEach, describe, expect, it, vi } from "vitest";

import RoleFormModal from "../role-form-modal";

const { createRole, updateRole } = vi.hoisted(() => ({
  createRole: vi.fn(),
  updateRole: vi.fn(),
}));

vi.mock("@/hooks/use-organization", () => ({
  useOrganizationRoles: () => ({ createRole, updateRole, isCreating: false, isUpdating: false }),
}));

const firstRole = { id: "role-1", name: "Manager", description: "First role", color: "rose" };
const secondRole = { id: "role-2", name: "Reviewer", description: null };

describe("RoleFormModal", () => {
  const onClose = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
    createRole.mockResolvedValue(undefined);
    updateRole.mockResolvedValue(undefined);
  });

  it("creates a role with entered fields and selected color", async () => {
    render(<RoleFormModal isOpen onClose={onClose} />);
    expect(screen.getByLabelText("Role Name")).toHaveValue("");
    expect(screen.getByLabelText("Description")).toHaveValue("");
    fireEvent.change(screen.getByLabelText("Role Name"), { target: { value: "Auditor" } });
    fireEvent.change(screen.getByLabelText("Description"), { target: { value: "Reviews records" } });
    fireEvent.click(screen.getByTitle("Emerald"));
    fireEvent.click(screen.getByRole("button", { name: "Create Role" }));

    await waitFor(() => expect(createRole).toHaveBeenCalledWith({
      name: "Auditor", description: "Reviews records", color: "emerald",
    }));
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(updateRole).not.toHaveBeenCalled();
  });

  it("restores create defaults when reopened", () => {
    const { rerender } = render(<RoleFormModal isOpen onClose={onClose} />);
    fireEvent.change(screen.getByLabelText("Role Name"), { target: { value: "Draft" } });
    fireEvent.change(screen.getByLabelText("Description"), { target: { value: "Draft description" } });
    fireEvent.click(screen.getByTitle("Rose"));
    rerender(<RoleFormModal isOpen={false} onClose={onClose} />);
    rerender(<RoleFormModal isOpen onClose={onClose} />);

    expect(screen.getByLabelText("Role Name")).toHaveValue("");
    expect(screen.getByLabelText("Description")).toHaveValue("");
    expect(screen.getByTitle("Slate")).toHaveClass("ring-4");
  });

  it("restores edit values on reopen and submits updates", async () => {
    const { rerender } = render(<RoleFormModal editingRole={firstRole} isOpen onClose={onClose} />);
    fireEvent.change(screen.getByLabelText("Role Name"), { target: { value: "Draft" } });
    fireEvent.change(screen.getByLabelText("Description"), { target: { value: "Draft description" } });
    fireEvent.click(screen.getByTitle("Cyan"));
    rerender(<RoleFormModal editingRole={firstRole} isOpen={false} onClose={onClose} />);
    rerender(<RoleFormModal editingRole={firstRole} isOpen onClose={onClose} />);

    expect(screen.getByLabelText("Role Name")).toHaveValue("Manager");
    expect(screen.getByLabelText("Description")).toHaveValue("First role");
    expect(screen.getByTitle("Rose")).toHaveClass("ring-4");
    fireEvent.click(screen.getByRole("button", { name: "Save Changes" }));
    await waitFor(() => expect(updateRole).toHaveBeenCalledWith({
      roleId: "role-1", data: { name: "Manager", description: "First role", color: "rose" },
    }));
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(createRole).not.toHaveBeenCalled();
  });

  it("resets fields when the role reference changes while open", () => {
    const { rerender } = render(<RoleFormModal editingRole={firstRole} isOpen onClose={onClose} />);
    fireEvent.change(screen.getByLabelText("Role Name"), { target: { value: "Draft" } });
    rerender(<RoleFormModal editingRole={{ ...firstRole }} isOpen onClose={onClose} />);
    expect(screen.getByLabelText("Role Name")).toHaveValue("Manager");

    rerender(<RoleFormModal editingRole={secondRole} isOpen onClose={onClose} />);
    expect(screen.getByLabelText("Role Name")).toHaveValue("Reviewer");
    expect(screen.getByLabelText("Description")).toHaveValue("");
    expect(screen.getByTitle("Slate")).toHaveClass("ring-4");
    rerender(<RoleFormModal isOpen onClose={onClose} />);
    expect(screen.getByLabelText("Role Name")).toHaveValue("");
    expect(screen.getByLabelText("Description")).toHaveValue("");
    expect(screen.getByTitle("Slate")).toHaveClass("ring-4");
  });
});
