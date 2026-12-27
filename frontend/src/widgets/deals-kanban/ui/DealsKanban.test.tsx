import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { Deal, PipelineStage } from "@/entities/deal";
import { DealsKanban } from "./DealsKanban";

const stages: PipelineStage[] = [
  { id: "st-1", name: "Новый лид", slug: "lead", position: 1, color: "#64748b", probability: 10, is_won: false, is_lost: false },
  { id: "st-2", name: "Успешно", slug: "won", position: 2, color: "#10b981", probability: 100, is_won: true, is_lost: false },
];

const deals: Deal[] = [
  {
    id: "d-1",
    title: "Enterprise подписка",
    amount: 42000,
    currency: "USD",
    stage_id: "st-1",
    status: "open",
    probability: 10,
    company_name: "Nordic Cloud",
    owner_id: "u-1",
    owner_name: "Мария Козлова",
    position: 0,
    description: "",
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  },
];

describe("DealsKanban", () => {
  it("renders pipeline columns and grouped deal cards", () => {
    render(
      <DealsKanban
        stages={stages}
        deals={deals}
        canEdit={true}
        onSelectDeal={vi.fn()}
        onMoveStage={vi.fn()}
      />
    );

    expect(screen.getByText("Новый лид")).toBeInTheDocument();
    expect(screen.getByText("Успешно")).toBeInTheDocument();
    expect(screen.getByText("Enterprise подписка")).toBeInTheDocument();
    expect(screen.getByText("Nordic Cloud")).toBeInTheDocument();
  });
});
