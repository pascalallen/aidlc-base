import { Money } from "./money";
import { Sku } from "../domain/sku";

export const total = (m: Money, s: Sku) => `${m}${s}`;
