import latin from './sr-Latn.json'
import cyrillic from './sr-Cyrl.json'
export type Text = typeof latin
export type Locale = 'sr-Latn' | 'sr-Cyrl'
export const translations = { 'sr-Latn': latin, 'sr-Cyrl': cyrillic }
