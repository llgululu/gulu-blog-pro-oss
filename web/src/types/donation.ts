export interface Donation {
  id: string
  name: string
  amount: number
  message?: string
  donated_at?: string
  created_at: string
}

export interface DonationInput {
  name: string
  amount: number
  message?: string
  donated_at?: string
}
