export interface Wine {
  id: string;
  name: string;
  varietal: string;
  year: number;
  region: string;
  location: string;
  drinkBy: number;
  price: number;
  consumed: boolean;
  tastingNotes?: string;
}