import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import type { Donation, DonationInput } from '@/types/donation'

// ---- public ----------------------------------------------------------------
export function getDonations() {
  return http.get<Donation[] | null>('/donations').then((d) => d ?? [])
}

// ---- admin -----------------------------------------------------------------
export function getAdminDonations() {
  return http.get<Donation[] | null>('/admin/donations').then((d) => d ?? [])
}

export function upsertDonation(input: DonationInput) {
  return http.post<Donation>('/admin/donations', trimTextFields(input, ['name', 'message']))
}

export function deleteDonation(id: string) {
  return http.delete<null>(`/admin/donations/${id}`)
}
