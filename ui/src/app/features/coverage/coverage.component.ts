import { ChangeDetectionStrategy } from '@angular/core';
import { Component } from '@angular/core';
import { signal } from '@angular/core';

@Component({
  selector: 'lev-coverage',
  standalone: true,
  imports: [],
  templateUrl: './coverage.component.html',
  styleUrl: './coverage.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush
})
export class CoverageComponent {
  protected readonly published = signal(68412);
  protected readonly notIndexed = signal(1234);
}
