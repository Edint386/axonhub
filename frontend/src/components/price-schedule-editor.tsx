import { memo, useCallback, useEffect, useMemo, useState } from 'react';
import { useFieldArray, useFormContext, useWatch, type Control, type FieldArrayPath, type FieldPath } from 'react-hook-form';
import { IconPlus, IconTrash, IconClock, IconCalendar, IconChevronDown, IconCheck } from '@tabler/icons-react';
import { format } from 'date-fns';
import { useTranslation } from 'react-i18next';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Switch } from '@/components/ui/switch';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Calendar } from '@/components/ui/calendar';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { AutoCompleteSelect } from '@/components/auto-complete-select';
import { GMTTimeZoneOptions } from '@/features/system/data/timezones';
import { Clock } from 'lucide-react';

const WEEKDAYS = [1, 2, 3, 4, 5, 6, 7] as const;
const HOURS = Array.from({ length: 24 }, (_, i) => i);
const MINUTES = Array.from({ length: 60 }, (_, i) => i);

// An empty mode marks cache-write items whose 5m/1h variants carry the rates (no aggregate).
type PricingMode = '' | 'flat_fee' | 'usage_per_unit' | 'usage_tiered' | 'usage_volume';
// custom: realtime per-second billing (duration_seconds), see CUSTOM_BRANCH_RULES.md section 5.
const priceItemCodes = [
  'prompt_tokens',
  'completion_tokens',
  'prompt_cached_tokens',
  'prompt_write_cached_tokens',
  'realtime_input_text_tokens',
  'realtime_input_audio_tokens',
  'realtime_output_text_tokens',
  'realtime_output_audio_tokens',
  'realtime_input_image_tokens',
  'realtime_cached_input_text_tokens',
  'realtime_cached_input_audio_tokens',
  'realtime_translation_audio_samples',
  'realtime_cached_input_image_tokens',,
  'duration_seconds',
] as const;
