import { ChangeDetectionStrategy } from '@angular/core';
import { Component } from '@angular/core';
import { signal } from '@angular/core';

@Component({
  selector: 'lev-aio-readiness',
  standalone: true,
  imports: [],
  templateUrl: './aio-readiness.component.html',
  styleUrl: './aio-readiness.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush
})
export class AioReadinessComponent {
  protected readonly readiness = signal(0);
  protected readonly fanout = signal(0);
}
