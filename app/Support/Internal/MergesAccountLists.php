<?php

/*
 * MergesAccountLists.php
 * Copyright (c) 2025 contact@financeflow.org
 *
 * This file is part of FinanceFlow (https://github.com/taskflow-org/taskflow).
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

declare(strict_types=1);

namespace App\Support\Internal;

use App\Services\Session\Constants;
use App\Services\Shared\Model\ImportServiceAccount;
use GrumpyDictator\FFIIIApiSupport\Model\Account;
use Illuminate\Support\Facades\Log;

trait MergesAccountLists
{
    private function mergeGenericAccountList(array $generic, array $financeflowIII): array
    {
        Log::debug('Now in mergeGenericAccountList');
        $return = [];

        /** @var ImportServiceAccount $account */
        foreach ($generic as $account) {
            Log::debug(sprintf(
                'Working on generic account name: "%s": id:"%s" (iban:"%s", number:"%s")',
                $account->name,
                $account->id,
                $account->iban,
                $account->bban
            ));

            $entry    = ['import_account' => $account, 'financeflow_iii_accounts' => [Constants::ASSET_ACCOUNTS => [], Constants::LIABILITIES => []]];

            // Always show all accounts, but sort matches to the top
            $filtered = $this->filterByAccountInfo($financeflowIII, $account);
            foreach ([Constants::ASSET_ACCOUNTS, Constants::LIABILITIES] as $key) {
                $matching                            = $filtered[$key];
                $all                                 = $financeflowIII[$key];

                Log::debug(sprintf('There are %d accounts in $financeflowIII[%s], and %d (is) are matching', count($financeflowIII[$key]), $key, count($matching)));

                // Remove matching from all to avoid duplicates
                $nonMatching                         = array_udiff($all, $matching, static fn (Account $a, Account $b) => $a->id <=> $b->id);

                // Concatenate: matches first, then the rest
                $entry['financeflow_iii_accounts'][$key] = array_merge($matching, $nonMatching);
            }
            $return[] = $entry;
        }
        Log::debug('done with mergeGenericAccountList');

        return $return;
    }

    private function filterByAccountInfo(array $applicationAccounts, ImportServiceAccount $importServiceAccount): array
    {
        Log::debug(sprintf(
            'Now filtering FinanceFlow accounts by IBAN "%s", number "%s" or name "%s" (in that order).',
            $importServiceAccount->iban,
            $importServiceAccount->bban,
            $importServiceAccount->name
        ));
        $result = [Constants::ASSET_ACCOUNTS => [], Constants::LIABILITIES => []];

        foreach ($applicationAccounts as $key => $set) {
            /** @var Account $applicationAccount */
            foreach ($set as $applicationAccount) {
                // match on IBAN!
                if ('' !== $importServiceAccount->iban && $importServiceAccount->iban === $applicationAccount->iban) {
                    $applicationAccount->match = true;
                    $result[$key][]            = $applicationAccount;

                    continue;
                }
                // match on IBAN, but based on the "number" field.
                if ('' !== $importServiceAccount->iban && $importServiceAccount->iban === $applicationAccount->accountNumber) {
                    $applicationAccount->match = true;
                    $result[$key][]            = $applicationAccount;

                    continue;
                }
                // match on account number
                if ('' !== $importServiceAccount->bban && $importServiceAccount->bban === $applicationAccount->accountNumber) {
                    $applicationAccount->match = true;
                    $result[$key][]            = $applicationAccount;

                    continue;
                }

                // match on name.
                if ('' !== $importServiceAccount->name && $importServiceAccount->name === $applicationAccount->name) {
                    $applicationAccount->match = true;
                    $result[$key][]            = $applicationAccount;

                    continue;
                }
            }
        }

        return $result;
    }

    protected function filterByCurrency(array $financeflowIII, string $currency): array
    {
        if ('' === $currency) {
            return [Constants::ASSET_ACCOUNTS => [], Constants::LIABILITIES => []];
        }
        $result = [Constants::ASSET_ACCOUNTS => [], Constants::LIABILITIES => []];

        foreach ($financeflowIII as $key => $accounts) {
            foreach ($accounts as $account) {
                if ($currency === $account->currencyCode) {
                    $result[$key][] = $account;
                }
            }
        }

        return $result;
    }

    protected function mergeLunchFlowAccountLists(array $lunchFlow, array $applicationAccounts): array
    {
        Log::debug('Now merging Lunch Flow account lists.');
        $generic = ImportServiceAccount::convertLunchFlowArray($lunchFlow);

        return $this->mergeGenericAccountList($generic, $applicationAccounts);
    }
}
