import type { AutoServicePoint } from './auto-service-points';
import type { ServiceOffer } from './service-offers';
import type { TagRequestStatus, TagRequestTag } from './tag-requests';

type OptionalText =
  | 'name_ru' | 'brand' | 'operator_name' | 'phone' | 'website' | 'image_url' | 'opening_hours'
  | 'description' | 'address' | 'street' | 'housenumber' | 'postcode' | 'price_category';

/** The card in the editor: unlike the API it uses an empty string for a missing value. */
export type AdminPoint = Omit<AutoServicePoint, 'source_url' | 'source_attribution'> & {
  operator_name: string;
  street: string;
  housenumber: string;
  postcode: string;
  is_active: boolean;
  created_at: string;
};

export type AdminPointResponse = Omit<AdminPoint, OptionalText | 'opening_hours_rules'> & Record<OptionalText, string | null> & {
  opening_hours_rules: AdminPoint['opening_hours_rules'] | null;
};

export interface PointSource {
  source: string;
  external_id: string;
  url: string;
  attribution: string;
  license: string;
  status: string;
  retrieved_at: string;
}

export interface PointMember {
  phone: string;
  display_name: string;
  role: 'owner' | 'manager' | 'staff';
  created_at: string;
}

export interface PointTag {
  tag: TagRequestTag;
  status: TagRequestStatus;
}

export interface PointPhone {
  id: string;
  phone: string;
  label: string;
  is_primary: boolean;
}

export interface DictionaryTag {
  id: string;
  name_ru: string;
  aliases: string[];
  work_group?: string | null;
}

export interface AdminPointPage {
  point: AdminPoint;
  sources: PointSource[];
  members: PointMember[];
  openAppeals: number;
  tags: PointTag[];
  phones: PointPhone[];
  offers: ServiceOffer[];
  makes: DictionaryTag[];
  works: DictionaryTag[];
}

export function fromResponse(response: AdminPointResponse): AdminPoint {
  return {
    ...response,
    name_ru: response.name_ru ?? '',
    brand: response.brand ?? '',
    operator_name: response.operator_name ?? '',
    phone: response.phone ?? '',
    website: response.website ?? '',
    image_url: response.image_url ?? '',
    opening_hours: response.opening_hours ?? '',
    description: response.description ?? '',
    address: response.address ?? '',
    street: response.street ?? '',
    housenumber: response.housenumber ?? '',
    postcode: response.postcode ?? '',
    price_category: (response.price_category ?? '') as AdminPoint['price_category'],
    opening_hours_rules: response.opening_hours_rules ?? [],
  };
}
