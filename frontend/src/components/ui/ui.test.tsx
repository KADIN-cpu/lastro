import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Pagination } from "./Page";
import { OrderStatusTag } from "./Tag";

describe("Pagination", () => {
  it("mostra o intervalo e navega", async () => {
    const onChange = vi.fn();
    render(<Pagination page={2} perPage={25} total={60} onChange={onChange} />);

    expect(screen.getByText("26–50 de 60")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: /próxima/i }));
    expect(onChange).toHaveBeenCalledWith(3);
  });

  it("desabilita botões nas pontas", () => {
    render(<Pagination page={1} perPage={25} total={10} onChange={() => {}} />);
    expect(screen.getByRole("button", { name: /anterior/i })).toBeDisabled();
    expect(screen.getByRole("button", { name: /próxima/i })).toBeDisabled();
  });
});

describe("OrderStatusTag", () => {
  it("traduz o status", () => {
    render(<OrderStatusTag status="submitted" />);
    expect(screen.getByText("Aguardando aprovação")).toBeInTheDocument();
  });
});
