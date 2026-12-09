import { ChangeDetectionStrategy } from '@angular/core';
import { Component } from '@angular/core';
import { signal } from '@angular/core';

@Component({
  selector: 'lev-overview',
  standalone: true,
  imports: [],
  templateUrl: './overview.component.html',
  styleUrl: './overview.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush
})
export class OverviewComponent {
  protected readonly clicks = signal(0);
  protected readonly indexed = signal(0);
}
