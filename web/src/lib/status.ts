import type { Status } from './api.gen'

/** The label shown with each recording status; never colour alone. */
export const statusLabels: Record<Status, string> = {
  none: '',
  willRecord: 'Will record',
  recording: 'Recording now',
  conflict: 'Conflict',
  skipped: "Won't record",
}
