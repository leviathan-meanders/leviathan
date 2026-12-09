import { ChangeDetectionStrategy } from '@angular/core';
import { Component } from '@angular/core';
import { signal } from '@angular/core';

@Component({
  selector: 'lev-performance',
  standalone: true,
  imports: [],
  templateUrl: './performance.component.html',
  styleUrl: './performance.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush
})
export class PerformanceComponent {
  protected readonly clicks = signal(120);
  protected readonly ctr = signal(0.1);
}
