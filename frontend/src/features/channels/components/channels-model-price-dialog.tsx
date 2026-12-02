import { memo, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { z } from 'zod';
import { useFieldArray, useForm, useWatch, type Control } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { IconCopy, IconDownload, IconPlus, IconTrash, IconUpload } from '@tabler/icons-react';
import { useVirtualizer } from '@tanstack/react-virtual';
import type { TFunction } from 'i18next';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AutoCompleteSelect } from '@/components/auto-complete-select';
import { ModelPriceEditor } from '@/components/model-price-editor';
import { PriceScheduleEditor } from '@/components/price-schedule-editor';
import { useProvidersData } from '@/features/models/data/providers';
import { type ProviderModel, type ProvidersData } from '@/features/models/data/providers.schema';
import { useGeneralSettings } from '@/features/system/data/system';
import { useChannels } from '../context/channels-context';
import { useChannelModelPrices, useSaveChannelModelPrices } from '../data/channels';
import {
  PricingMode,
  PriceItemCode,
  saveChannelModelPriceInputSchema,
  type ModelPrice,
  type SaveChannelModelPriceInput,
} from '../data/schema';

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
