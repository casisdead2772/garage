import type { FuelEntry, GarageDocument, GarageVehicle, GarageVehicleDetail, MaintenanceEntry, MaintenanceReminder } from "@/lib/garage";

/** The form that is open. Forms of a vehicle keep the vehicle they were opened for. */
export type Editor =
  | { kind: "vehicle"; vehicle?: GarageVehicle }
  | { kind: "usual"; vehicle: GarageVehicle }
  | { kind: "entry"; vehicle: GarageVehicleDetail; entry?: MaintenanceEntry; completed?: MaintenanceReminder }
  | { kind: "fuel"; vehicle: GarageVehicleDetail; entry?: FuelEntry }
  | { kind: "reminder"; vehicle: GarageVehicleDetail; reminder?: MaintenanceReminder }
  | { kind: "odometer"; vehicle: GarageVehicleDetail }
  | { kind: "document"; vehicle: GarageVehicleDetail; document?: GarageDocument }
  | { kind: "share"; vehicle: GarageVehicleDetail }
  | { kind: "deleted" };

export type SectionProps = { vehicle: GarageVehicleDetail; onEdit: (editor: Editor) => void };
