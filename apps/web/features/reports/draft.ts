import { fullPhone } from "@/lib/phone";
import { inputToMinor, minorToInput, optionalNumber } from "@/features/garage/use-draft";
import { lineTotal, type Recognition, type ReportInput, type ServiceReport } from "@/lib/reports";

/** A line of the form; numbers are kept as they are typed. */
export type Line = {
  key: string;
  kind: "labor" | "part";
  title: string;
  workId: string;
  quantity: string;
  unit: string;
  price: string;
  repeatKm: string;
  repeatMonths: string;
  /** Read from a photo with little confidence and not touched since. */
  uncertain: boolean;
};

export type Draft = {
  customerName: string;
  customerPhone: string;
  vehicle: string;
  plate: string;
  performedOn: string;
  odometer: string;
  recommendations: string;
  lines: Line[];
  /** Fields outside the lines to check after a photo. */
  uncertain: string[];
};

let lastKey = 0;
export const newLine = (kind: Line["kind"], patch: Partial<Line> = {}): Line => ({
  key: `line-${lastKey += 1}`, kind, title: "", workId: "", quantity: "1", unit: "шт", price: "", repeatKm: "", repeatMonths: "", uncertain: false, ...patch,
});

export function toDraft(report: ServiceReport): Draft {
  return {
    customerName: report.customer_name,
    customerPhone: report.customer_phone,
    vehicle: report.vehicle_description,
    plate: report.vehicle_plate,
    performedOn: report.performed_on,
    odometer: report.odometer_km?.toString() ?? "",
    recommendations: report.recommendations,
    uncertain: [],
    lines: report.items.map((item) => newLine(item.kind, {
      title: item.title,
      workId: item.work_tag_id ?? "",
      quantity: item.quantity.toString(),
      unit: item.unit,
      // An unknown price of a draft is stored as zero and must still be asked for.
      price: item.unit_price_minor === 0 && report.status === "draft" ? "" : minorToInput(item.unit_price_minor),
      repeatKm: item.repeat_every_km?.toString() ?? "",
      repeatMonths: item.repeat_every_months?.toString() ?? "",
    })),
  };
}

export function draftLineTotal(line: Line): number {
  return lineTotal(Number(line.quantity) || 0, inputToMinor(line.price) ?? 0);
}

export function toInput(draft: Draft, version: number): ReportInput {
  const lines = draft.lines.filter((line) => line.title.trim());
  return {
    version,
    customer_name: draft.customerName.trim(),
    customer_phone: fullPhone(draft.customerPhone),
    vehicle_description: draft.vehicle.trim(),
    vehicle_plate: draft.plate.trim(),
    performed_on: draft.performedOn,
    odometer_km: optionalNumber(draft.odometer),
    recommendations: draft.recommendations.trim(),
    total_minor: lines.reduce((sum, line) => sum + draftLineTotal(line), 0),
    items: lines.map((line) => ({
      kind: line.kind,
      title: line.title.trim(),
      work_tag_id: line.kind === "labor" && line.workId ? line.workId : null,
      quantity: Number(line.quantity) || 1,
      unit: line.unit.trim(),
      unit_price_minor: inputToMinor(line.price) ?? 0,
      repeat_every_km: line.kind === "labor" ? optionalNumber(line.repeatKm) : null,
      repeat_every_months: line.kind === "labor" ? optionalNumber(line.repeatMonths) : null,
    })),
  };
}

/** Adds what was read from a photo. Values that a person has typed are never replaced. */
export function applyRecognition(draft: Draft, result: Recognition): Draft {
  const lines = [...draft.lines];
  for (const read of result.lines) {
    const values = { title: read.title, quantity: read.quantity.toString(), unit: read.unit, price: minorToInput(read.unit_price_minor), uncertain: read.uncertain };
    // The booked work is already there and only waits for its price.
    const waiting = lines.findIndex((line) => line.kind === read.kind && !line.price
      && (line.workId ? line.workId === read.work_tag_id : line.title.trim().toLowerCase() === read.title.toLowerCase()));
    if (waiting >= 0) lines[waiting] = { ...lines[waiting], ...values, title: lines[waiting].title };
    else lines.push(newLine(read.kind, { ...values, workId: read.work_tag_id ?? "" }));
  }
  const takesOdometer = !draft.odometer && result.odometer_km !== null;
  const takesText = !draft.recommendations.trim() && result.recommendations !== "";
  return {
    ...draft,
    lines,
    odometer: takesOdometer ? String(result.odometer_km) : draft.odometer,
    recommendations: takesText ? result.recommendations : draft.recommendations,
    uncertain: result.uncertain.filter((field) => field === "total" || (field === "odometer" && takesOdometer) || (field === "recommendations" && takesText)),
  };
}
