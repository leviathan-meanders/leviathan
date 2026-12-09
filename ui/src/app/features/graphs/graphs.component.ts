import { ChangeDetectionStrategy } from '@angular/core';
import { Component } from '@angular/core';
import { signal } from '@angular/core';

@Component({
  selector: 'lev-graphs',
  standalone: true,
  imports: [],
  templateUrl: './graphs.component.html',
  styleUrl: './graphs.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush
})
export class GraphsComponent {
  protected readonly clusters = signal(0);
  protected readonly links = signal(0);
}
