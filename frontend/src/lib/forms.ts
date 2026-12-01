import type { FieldValues, Path, UseFormSetError } from "react-hook-form";
import { ApiError } from "./api";

/**
 * Copies field errors returned by the API (422) into react-hook-form, so a
 * rule only the server knows ("SKU já existe") shows up next to the input.
 * `rename` maps API field names to form field names when they differ.
 */
export function applyServerErrors<T extends FieldValues>(
  err: unknown,
  setError: UseFormSetError<T>,
  rename: Record<string, string> = {},
) {
  if (!(err instanceof ApiError)) {
    setError("root" as Path<T>, { message: "Não foi possível salvar. Tente novamente." });
    return;
  }
  const entries = Object.entries(err.fields);
  if (entries.length === 0) {
    setError("root" as Path<T>, { message: err.message });
    return;
  }
  for (const [field, message] of entries) {
    setError((rename[field] ?? field) as Path<T>, { message });
  }
}
